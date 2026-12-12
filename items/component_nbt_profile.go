package items

import (
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/go-mclib/data/blocks"
	"github.com/go-mclib/data/registries"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

var _ = registerNBTBridges(func() map[int32]nbtBridge {
	return map[int32]nbtBridge{
		ComponentProfile:    wireBridge(profileNBT, writeProfileNBT),
		ComponentCanBreak:   wireBridge(adventurePredicateNBT, writeAdventurePredicateNBT),
		ComponentCanPlaceOn: wireBridge(adventurePredicateNBT, writeAdventurePredicateNBT),
	}
})

// profileProperty is an authlib GameProfile property.
type profileProperty struct {
	name, value string
	signature   *string
}

// profileNBT renders a ResolvableProfile like vanilla's FULL_CODEC: a complete
// GameProfile as {id, name, properties?}, a partial one as {name?, id?,
// properties?}, both followed by the PlayerSkin.Patch fields.
func profileNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	result := nbt.Compound{}
	complete, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	if complete {
		id, err := r.ReadUUID()
		if err != nil {
			return nil, err
		}
		name, err := r.ReadString(maxPlayerNameLen)
		if err != nil {
			return nil, err
		}
		result["id"], result["name"] = uuidIntArray(id), nbt.String(name)
	} else {
		present, err := r.ReadBool()
		if err != nil {
			return nil, err
		}
		if present {
			name, err := r.ReadString(maxPlayerNameLen)
			if err != nil {
				return nil, err
			}
			result["name"] = nbt.String(name)
		}
		if present, err = r.ReadBool(); err != nil {
			return nil, err
		}
		if present {
			id, err := r.ReadUUID()
			if err != nil {
				return nil, err
			}
			result["id"] = uuidIntArray(id)
		}
	}
	count, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	if count < 0 || count > maxProfileProperties {
		return nil, fmt.Errorf("profile property count %d outside 0..%d", count, maxProfileProperties)
	}
	if count > 0 {
		properties := nbt.List{ElementType: nbt.TagCompound}
		for range int(count) {
			name, err := r.ReadString(maxProfilePropertyNameLen)
			if err != nil {
				return nil, err
			}
			value, err := r.ReadString(maxStringLen)
			if err != nil {
				return nil, err
			}
			property := nbt.Compound{"name": nbt.String(name), "value": nbt.String(value)}
			present, err := r.ReadBool()
			if err != nil {
				return nil, err
			}
			if present {
				signature, err := r.ReadString(maxProfileSignatureLen)
				if err != nil {
					return nil, err
				}
				property["signature"] = nbt.String(signature)
			}
			properties.Elements = append(properties.Elements, property)
		}
		result["properties"] = properties
	}
	for _, field := range []string{"texture", "cape", "elytra"} {
		texture, err := readOptionalIdentifier(r)
		if err != nil {
			return nil, err
		}
		if texture != "" {
			result[field] = nbt.String(texture)
		}
	}
	present, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	if present {
		slim, err := r.ReadBool()
		if err != nil {
			return nil, err
		}
		result["model"] = nbt.String("wide")
		if slim {
			result["model"] = nbt.String("slim")
		}
	}
	return result, nil
}

// writeProfileNBT parses ResolvableProfile.CODEC: a bare player name, or a
// compound that is a complete GameProfile when both id and name are present
// and a partial profile otherwise.
func writeProfileNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	if text, ok := value.(nbt.String); ok {
		name := string(text)
		if err := validatePlayerName(name); err != nil {
			return err
		}
		w.WriteBool(false)
		w.WriteBool(true)
		w.WriteString(ns.String(name))
		w.WriteBool(false) // no id
		w.WriteVarInt(0)   // no properties
		for range 4 {      // empty skin patch
			w.WriteBool(false)
		}
		return nil
	}
	compound, ok := value.(nbt.Compound)
	if !ok {
		return fmt.Errorf("Not a string or map: %v", value)
	}
	var name *string
	if tag, present := compound["name"]; present {
		text, ok := tag.(nbt.String)
		if !ok {
			return fmt.Errorf("Not a string")
		}
		if err := validatePlayerName(string(text)); err != nil {
			return err
		}
		value := string(text)
		name = &value
	}
	var id *ns.UUID
	if tag, present := compound["id"]; present {
		uuid, err := uuidFromNBT(tag)
		if err != nil {
			return err
		}
		id = &uuid
	}
	var properties []profileProperty
	if tag, present := compound["properties"]; present {
		var err error
		if properties, err = profilePropertiesFromNBT(tag); err != nil {
			return err
		}
	}
	var textures [3]string
	for i, field := range []string{"texture", "cape", "elytra"} {
		tag, present := compound[field]
		if !present {
			continue
		}
		text, ok := tag.(nbt.String)
		if !ok {
			return fmt.Errorf("Not a string")
		}
		if textures[i], ok = identifierOf(string(text)); !ok {
			return fmt.Errorf("Not a valid resource location: %s", text)
		}
	}
	model := ""
	if tag, present := compound["model"]; present {
		text, ok := tag.(nbt.String)
		if !ok || text != "slim" && text != "wide" {
			return fmt.Errorf("Unknown element name: %v", nbt.ToString(tag))
		}
		model = string(text)
	}

	complete := name != nil && id != nil
	w.WriteBool(ns.Boolean(complete))
	if complete {
		w.WriteUUID(*id)
		w.WriteString(ns.String(*name))
	} else {
		w.WriteBool(ns.Boolean(name != nil))
		if name != nil {
			w.WriteString(ns.String(*name))
		}
		w.WriteBool(ns.Boolean(id != nil))
		if id != nil {
			w.WriteUUID(*id)
		}
	}
	w.WriteVarInt(ns.VarInt(len(properties)))
	for _, property := range properties {
		w.WriteString(ns.String(property.name))
		w.WriteString(ns.String(property.value))
		w.WriteBool(ns.Boolean(property.signature != nil))
		if property.signature != nil {
			w.WriteString(ns.String(*property.signature))
		}
	}
	for _, texture := range textures {
		writeOptionalIdentifier(w, texture)
	}
	w.WriteBool(ns.Boolean(model != ""))
	if model != "" {
		w.WriteBool(model == "slim")
	}
	return nil
}

// validatePlayerName is ExtraCodecs.PLAYER_NAME.
func validatePlayerName(name string) error {
	if err := validateStringLength(name, maxPlayerNameLen); err != nil {
		return err
	}
	if strings.ContainsFunc(name, func(c rune) bool { return c <= 32 || c >= 127 }) {
		return fmt.Errorf("Player name contained disallowed characters: '%s'", name)
	}
	return nil
}

// validateStringLength is Codec.string(0, max), measured in UTF-16 units.
func validateStringLength(value string, max int) error {
	if length := len(utf16.Encode([]rune(value))); length > max {
		return fmt.Errorf("String \"%s\" is too long: %d, expected range [0-%d]", value, length, max)
	}
	return nil
}

// profilePropertiesFromNBT parses ExtraCodecs.PROPERTY_MAP: the legacy
// {name: [values]} map, else a list of {name, value, signature?}.
func profilePropertiesFromNBT(value nbt.Tag) ([]profileProperty, error) {
	var properties []profileProperty
	switch value := value.(type) {
	case nbt.Compound:
		if len(value) > maxProfileProperties {
			return nil, fmt.Errorf("Cannot have more than %d properties, but was %d", maxProfileProperties, len(value))
		}
		for _, name := range slices.Sorted(maps.Keys(value)) {
			values, ok := value[name].(nbt.List)
			if !ok {
				return nil, fmt.Errorf("Not a list: %s", nbt.ToString(value[name]))
			}
			for _, element := range values.Elements {
				text, ok := element.(nbt.String)
				if !ok {
					return nil, fmt.Errorf("Not a string")
				}
				properties = append(properties, profileProperty{name: name, value: string(text)})
			}
		}
	case nbt.List:
		if len(value.Elements) > maxProfileProperties {
			return nil, fmt.Errorf("List is too long: %d, expected range [0-%d]", len(value.Elements), maxProfileProperties)
		}
		for _, element := range value.Elements {
			entry, ok := element.(nbt.Compound)
			if !ok {
				return nil, fmt.Errorf("Not a map: %s", nbt.ToString(element))
			}
			var property profileProperty
			for _, field := range []string{"name", "value"} {
				tag, present := entry[field]
				if !present {
					return nil, fmt.Errorf("No key %s in MapLike[%s]", field, nbt.ToString(entry))
				}
				text, ok := tag.(nbt.String)
				if !ok {
					return nil, fmt.Errorf("Not a string")
				}
				if field == "name" {
					property.name = string(text)
				} else {
					property.value = string(text)
				}
			}
			if tag, present := entry["signature"]; present {
				text, ok := tag.(nbt.String)
				if !ok {
					return nil, fmt.Errorf("Not a string")
				}
				if err := validateStringLength(string(text), maxProfileSignatureLen); err != nil {
					return nil, err
				}
				signature := string(text)
				property.signature = &signature
			}
			properties = append(properties, property)
		}
	default:
		return nil, fmt.Errorf("Not a map or list: %v", value)
	}
	// GAME_PROFILE_PROPERTIES limits, which the legacy map form can exceed
	if len(properties) > maxProfileProperties {
		return nil, fmt.Errorf("profile property count %d outside 0..%d", len(properties), maxProfileProperties)
	}
	for _, property := range properties {
		if err := validateStringLength(property.name, maxProfilePropertyNameLen); err != nil {
			return nil, err
		}
		if err := validateStringLength(property.value, maxStringLen); err != nil {
			return nil, err
		}
	}
	return properties, nil
}

// uuidIntArray is UUIDUtil.CODEC's encoding: four big-endian ints.
func uuidIntArray(id ns.UUID) nbt.IntArray {
	ints := make(nbt.IntArray, 4)
	for i := range ints {
		ints[i] = int32(binary.BigEndian.Uint32(id[i*4:]))
	}
	return ints
}

// uuidFromNBT is UUIDUtil.CODEC: an int stream (any numeric collection) of
// exactly four ints.
func uuidFromNBT(value nbt.Tag) (ns.UUID, error) {
	var ints []int32
	switch value := value.(type) {
	case nbt.IntArray:
		ints = value
	case nbt.ByteArray:
		for _, b := range value {
			ints = append(ints, int32(int8(b)))
		}
	case nbt.LongArray:
		for _, l := range value {
			ints = append(ints, int32(l))
		}
	case nbt.List:
		for _, element := range value.Elements {
			n, ok := nbt.NumericInt(element)
			if !ok {
				return ns.UUID{}, fmt.Errorf("Some elements are not numbers: %v", nbt.ToString(value))
			}
			ints = append(ints, n)
		}
	default:
		return ns.UUID{}, fmt.Errorf("Not a list: %s", nbt.ToString(value))
	}
	if len(ints) != 4 {
		return ns.UUID{}, fmt.Errorf("Input is not a list of 4 ints")
	}
	var id ns.UUID
	for i, n := range ints {
		binary.BigEndian.PutUint32(id[i*4:], uint32(n))
	}
	return id, nil
}

// adventurePredicateNBT renders AdventureModePredicate.CODEC: a lone
// BlockPredicate bare (compactListCodec), otherwise a list.
func adventurePredicateNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	count, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	if count < 0 {
		return nil, fmt.Errorf("negative block predicate count %d", count)
	}
	list := nbt.List{ElementType: nbt.TagCompound}
	for range int(count) {
		predicate, err := blockPredicateNBT(r)
		if err != nil {
			return nil, err
		}
		list.Elements = append(list.Elements, predicate)
	}
	if len(list.Elements) == 1 {
		return list.Elements[0], nil
	}
	return list, nil
}

func blockPredicateNBT(r *ns.PacketBuffer) (nbt.Compound, error) {
	result := nbt.Compound{}
	entries, err := readOptionalHolderSet(r, "block", blocks.Name)
	if err != nil {
		return nil, err
	}
	if entries != nil {
		if len(entries) == 1 {
			result["blocks"] = nbt.String(entries[0])
		} else {
			result["blocks"] = holderSetNBT(entries)
		}
	}
	present, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	if present {
		count, err := r.ReadVarInt()
		if err != nil {
			return nil, err
		}
		if count < 0 {
			return nil, fmt.Errorf("negative state property count %d", count)
		}
		state := nbt.Compound{}
		for range int(count) {
			matcher, err := readPropertyMatcher(r)
			if err != nil {
				return nil, err
			}
			if matcher.Exact {
				state[matcher.Name] = nbt.String(matcher.Value)
				continue
			}
			ranged := nbt.Compound{}
			if matcher.Min != nil {
				ranged["min"] = nbt.String(*matcher.Min)
			}
			if matcher.Max != nil {
				ranged["max"] = nbt.String(*matcher.Max)
			}
			state[matcher.Name] = ranged
		}
		result["state"] = state
	}
	if present, err = r.ReadBool(); err != nil {
		return nil, err
	}
	if present {
		tag, err := r.ReadNBT()
		if err != nil {
			return nil, err
		}
		if _, ok := tag.(nbt.Compound); !ok {
			return nil, fmt.Errorf("block predicate nbt must be a compound")
		}
		result["nbt"] = nbt.String(nbt.ToString(tag)) // NbtPredicate encodes as SNBT
	}

	count, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	if count < 0 {
		return nil, fmt.Errorf("negative component count %d", count)
	}
	if count > 0 {
		components := nbt.Compound{}
		for range int(count) {
			id, err := r.ReadVarInt()
			if err != nil {
				return nil, err
			}
			data, err := decodeComponentWire(r, id)
			if err != nil {
				return nil, err
			}
			name := registries.DataComponentType.ByID(int32(id))
			bridge, ok := nbtBridges[int32(id)]
			if !ok {
				return nil, fmt.Errorf("component %s has no NBT form", name)
			}
			var scratch Components
			if err := applyComponent(&scratch, int32(id), data); err != nil {
				return nil, err
			}
			value, err := bridge.toNBT(&scratch, data)
			if err != nil {
				return nil, err
			}
			if value == nil {
				return nil, fmt.Errorf("component %s has no NBT form", name)
			}
			components[name] = value
		}
		result["components"] = components
	}

	count, err = r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	if count < 0 || count > maxPartialComponentPredicates {
		return nil, fmt.Errorf("invalid component predicate count %d", count)
	}
	if count > 0 {
		predicates := nbt.Compound{}
		for range int(count) {
			predicateType, err := r.ReadBool()
			if err != nil {
				return nil, err
			}
			id, err := r.ReadVarInt()
			if err != nil {
				return nil, err
			}
			value, err := r.ReadNBT()
			if err != nil {
				return nil, err
			}
			registry := registries.DataComponentType
			if predicateType {
				registry = registries.DataComponentPredicateType
			} else {
				value = nbt.Compound{} // AnyValue's unit codec
			}
			name := registry.ByID(int32(id))
			if name == "" {
				return nil, fmt.Errorf("unknown %s id %d", registry.Identifier, id)
			}
			predicates[name] = value
		}
		result["predicates"] = predicates
	}
	return result, nil
}

// writeAdventurePredicateNBT parses AdventureModePredicate.CODEC: a single
// BlockPredicate or a non-empty list of them.
func writeAdventurePredicateNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	var predicates []nbt.Tag
	switch value := value.(type) {
	case nbt.Compound:
		predicates = []nbt.Tag{value}
	case nbt.List:
		if len(value.Elements) == 0 {
			return fmt.Errorf("List must have contents")
		}
		predicates = value.Elements
	default:
		return fmt.Errorf("Not a map or list: %v", value)
	}
	w.WriteVarInt(ns.VarInt(len(predicates)))
	for _, predicate := range predicates {
		compound, ok := predicate.(nbt.Compound)
		if !ok {
			return fmt.Errorf("Not a map: %s", nbt.ToString(predicate))
		}
		if err := writeBlockPredicateNBT(w, compound); err != nil {
			return err
		}
	}
	return nil
}

func writeBlockPredicateNBT(w *ns.PacketBuffer, compound nbt.Compound) error {
	var entries []string
	if tag, present := compound["blocks"]; present {
		var err error
		if entries, err = blockHolderSetFromNBT(tag); err != nil {
			return err
		}
	}
	if err := writeOptionalHolderSet(w, "block", entries, blocks.ID); err != nil {
		return err
	}

	stateTag, present := compound["state"]
	w.WriteBool(ns.Boolean(present))
	if present {
		state, ok := stateTag.(nbt.Compound)
		if !ok {
			return fmt.Errorf("Not a map: %s", nbt.ToString(stateTag))
		}
		w.WriteVarInt(ns.VarInt(len(state)))
		for _, name := range slices.Sorted(maps.Keys(state)) {
			w.WriteString(ns.String(name))
			switch matcher := state[name].(type) {
			case nbt.String:
				w.WriteBool(true)
				w.WriteString(ns.String(matcher))
			case nbt.Compound:
				w.WriteBool(false)
				for _, bound := range []string{"min", "max"} {
					tag, present := matcher[bound]
					w.WriteBool(ns.Boolean(present))
					if !present {
						continue
					}
					text, ok := tag.(nbt.String)
					if !ok {
						return fmt.Errorf("Not a string")
					}
					w.WriteString(ns.String(text))
				}
			default:
				return fmt.Errorf("state property %s must be a string or a {min, max} range, got %v", name, state[name])
			}
		}
	}

	nbtTag, present := compound["nbt"]
	w.WriteBool(ns.Boolean(present))
	if present {
		var tag nbt.Compound
		switch value := nbtTag.(type) {
		case nbt.String:
			parsed, err := nbt.Parse(string(value))
			if err != nil {
				return err
			}
			if tag, present = parsed.(nbt.Compound); !present {
				return fmt.Errorf("Expected compound tag, got %s", nbt.ToString(parsed))
			}
		case nbt.Compound:
			tag = value
		default:
			return fmt.Errorf("Not a string or map: %v", nbtTag)
		}
		if err := w.WriteNBT(tag); err != nil {
			return err
		}
	}

	if err := writeExactComponentsNBT(w, compound["components"]); err != nil {
		return err
	}
	return writePartialPredicatesNBT(w, compound["predicates"])
}

// blockHolderSetFromNBT parses a block HolderSet: "#tag", an id, or a list of ids.
func blockHolderSetFromNBT(value nbt.Tag) ([]string, error) {
	const registry = "minecraft:block"
	if text, ok := value.(nbt.String); ok {
		if raw, isTag := strings.CutPrefix(string(text), "#"); isTag {
			tag, ok := identifierOf(raw)
			if !ok {
				return nil, fmt.Errorf("Not a valid resource location: %s", raw)
			}
			if _, ok := registries.TagData[registry][tag]; !ok {
				return nil, fmt.Errorf("Missing tag: '%s' in '%s'", tag, registry)
			}
			return []string{"#" + tag}, nil
		}
	}
	entries, err := holderSetFromNBT(value)
	if err != nil {
		return nil, err
	}
	for i, entry := range entries {
		id, ok := identifierOf(entry)
		if !ok {
			return nil, fmt.Errorf("Not a valid resource location: %s", entry)
		}
		if blocks.ID(id) < 0 {
			return nil, fmt.Errorf("Failed to get element %s from registry %s", id, registry)
		}
		entries[i] = id
	}
	return entries, nil
}

// writeExactComponentsNBT writes DataComponentExactPredicate: component id to
// value, each value bridged to its wire payload.
func writeExactComponentsNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	if value == nil {
		w.WriteVarInt(0)
		return nil
	}
	components, ok := value.(nbt.Compound)
	if !ok {
		return fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	w.WriteVarInt(ns.VarInt(len(components)))
	for _, key := range slices.Sorted(maps.Keys(components)) {
		name, ok := identifierOf(key)
		if !ok {
			return fmt.Errorf("Not a valid resource location: %s", key)
		}
		id := registries.DataComponentType.Get(name)
		if id < 0 {
			return fmt.Errorf("Unknown registry key in ResourceKey[minecraft:root / minecraft:data_component_type]: %s", name)
		}
		bridge, ok := nbtBridges[id]
		if !ok {
			return fmt.Errorf("component %s has no NBT form", name)
		}
		data, err := bridge.fromNBT(components[key])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		w.WriteVarInt(ns.VarInt(id))
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}

// writePartialPredicatesNBT writes DataComponentPredicate's map: a predicate
// type with its value, or a component type for an any-value check.
func writePartialPredicatesNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	if value == nil {
		w.WriteVarInt(0)
		return nil
	}
	predicates, ok := value.(nbt.Compound)
	if !ok {
		return fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	if len(predicates) > maxPartialComponentPredicates {
		return fmt.Errorf("invalid component predicate count %d", len(predicates))
	}
	w.WriteVarInt(ns.VarInt(len(predicates)))
	for _, key := range slices.Sorted(maps.Keys(predicates)) {
		name, ok := identifierOf(key)
		if !ok {
			return fmt.Errorf("Not a valid resource location: %s", key)
		}
		predicate := predicates[key]
		if id := registries.DataComponentPredicateType.Get(name); id >= 0 {
			w.WriteBool(true)
			w.WriteVarInt(ns.VarInt(id))
			if err := w.WriteNBT(predicate); err != nil {
				return err
			}
			continue
		}
		id := registries.DataComponentType.Get(name)
		if id < 0 {
			return fmt.Errorf("Failed to parse either. First: Unknown registry key in ResourceKey[minecraft:root / minecraft:data_component_predicate_type]: %s; Second: Unknown registry key in ResourceKey[minecraft:root / minecraft:data_component_type]: %s", name, name)
		}
		if _, ok := predicate.(nbt.Compound); !ok {
			return fmt.Errorf("Not a map: %s", nbt.ToString(predicate))
		}
		w.WriteBool(false)
		w.WriteVarInt(ns.VarInt(id))
		if err := w.WriteNBT(nbt.Compound{}); err != nil {
			return err
		}
	}
	return nil
}
