package items

import (
	"fmt"
	"math"
	"strings"

	"github.com/go-mclib/data/registries"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// Entity-variant, damage type, custom model data and holder-set component bridges.
var _ = registerNBTBridges(func() map[int32]nbtBridge {
	sync := func(name string) *registries.Registry { return registries.SynchronizedEntries[name] }
	dyes := dyeNameMap()
	return map[int32]nbtBridge{
		ComponentVillagerVariant:       registryHolderBridge(registries.VillagerType),
		ComponentWolfVariant:           registryHolderBridge(sync("minecraft:wolf_variant")),
		ComponentWolfSoundVariant:      registryHolderBridge(sync("minecraft:wolf_sound_variant")),
		ComponentPigVariant:            registryHolderBridge(sync("minecraft:pig_variant")),
		ComponentPigSoundVariant:       registryHolderBridge(sync("minecraft:pig_sound_variant")),
		ComponentCowVariant:            registryHolderBridge(sync("minecraft:cow_variant")),
		ComponentCowSoundVariant:       registryHolderBridge(sync("minecraft:cow_sound_variant")),
		ComponentChickenVariant:        registryHolderBridge(sync("minecraft:chicken_variant")),
		ComponentChickenSoundVariant:   registryHolderBridge(sync("minecraft:chicken_sound_variant")),
		ComponentZombieNautilusVariant: registryHolderBridge(sync("minecraft:zombie_nautilus_variant")),
		ComponentFrogVariant:           registryHolderBridge(sync("minecraft:frog_variant")),
		ComponentCatVariant:            registryHolderBridge(sync("minecraft:cat_variant")),
		ComponentCatSoundVariant:       registryHolderBridge(sync("minecraft:cat_sound_variant")),
		ComponentDamageType:            registryHolderBridge(damageTypes),

		ComponentWolfCollar:   aquaticVariantBridge(dyes),
		ComponentCatCollar:    aquaticVariantBridge(dyes),
		ComponentSheepColor:   aquaticVariantBridge(dyes),
		ComponentShulkerColor: aquaticVariantBridge(dyes),

		ComponentFoxVariant:       aquaticVariantBridge(map[int32]string{0: "red", 1: "snow"}),
		ComponentSalmonSize:       aquaticVariantBridge(map[int32]string{0: "small", 1: "medium", 2: "large"}),
		ComponentParrotVariant:    aquaticVariantBridge(map[int32]string{0: "red_blue", 1: "blue", 2: "green", 3: "yellow_blue", 4: "gray"}),
		ComponentMooshroomVariant: aquaticVariantBridge(map[int32]string{0: "red", 1: "brown"}),
		ComponentRabbitVariant: aquaticVariantBridge(map[int32]string{
			0: "brown", 1: "white", 2: "black", 3: "white_splotched", 4: "gold", 5: "salt", 99: "evil"}),
		ComponentHorseVariant: aquaticVariantBridge(map[int32]string{
			0: "white", 1: "creamy", 2: "chestnut", 3: "brown", 4: "black", 5: "gray", 6: "dark_brown"}),
		ComponentLlamaVariant: aquaticVariantBridge(map[int32]string{0: "creamy", 1: "white", 2: "brown", 3: "gray"}),

		ComponentProvidesBannerPatterns: holderSetComponentBridge(sync("minecraft:banner_pattern"), ""),
		ComponentDamageResistant:        holderSetComponentBridge(damageTypes, "types"),
		ComponentRepairable:             holderSetComponentBridge(registries.Item, "items"),

		ComponentCustomModelData: wireBridge(customModelDataNBT, writeCustomModelDataNBT),
	}
})

// qualifiedID namespaces a bare identifier the way vanilla Identifier parsing does.
func qualifiedID(name string) string {
	if !strings.Contains(name, ":") {
		return "minecraft:" + name
	}
	return name
}

// registryHolderBridge bridges a Holder component encoded with vanilla's
// RegistryFixedCodec (NBT: entry id) and ByteBufCodecs.holderRegistry (wire: VarInt id).
func registryHolderBridge(registry *registries.Registry) nbtBridge {
	return wireBridge(
		func(r *ns.PacketBuffer) (nbt.Tag, error) {
			id, err := r.ReadVarInt()
			if err != nil {
				return nil, err
			}
			name := registry.ByID(int32(id))
			if name == "" {
				return nil, fmt.Errorf("unknown %s id %d", registry.Identifier, id)
			}
			return nbt.String(name), nil
		},
		func(w *ns.PacketBuffer, value nbt.Tag) error {
			text, ok := value.(nbt.String)
			if !ok {
				return fmt.Errorf("Not a string")
			}
			name := qualifiedID(string(text))
			id := registry.Get(name)
			if id < 0 {
				return fmt.Errorf("Failed to get element %s from registry %s", name, registry.Identifier)
			}
			return w.WriteVarInt(ns.VarInt(id))
		})
}

// holderSetComponentBridge bridges a vanilla HolderSet ("#tag", id or id list),
// wrapped in a compound under field when field is non-empty.
func holderSetComponentBridge(registry *registries.Registry, field string) nbtBridge {
	return wireBridge(
		func(r *ns.PacketBuffer) (nbt.Tag, error) {
			entries, err := readHolderSet(r, registry.Identifier, registry.ByID)
			if err != nil {
				return nil, err
			}
			tag := holderSetNBT(entries)
			if len(entries) == 1 {
				tag = nbt.String(entries[0]) // compactListCodec writes a single entry bare
			}
			if field != "" {
				return nbt.Compound{field: tag}, nil
			}
			return tag, nil
		},
		func(w *ns.PacketBuffer, value nbt.Tag) error {
			if field != "" {
				compound, ok := value.(nbt.Compound)
				if !ok {
					return fmt.Errorf("Not a map: %s", nbt.ToString(value))
				}
				if value, ok = compound[field]; !ok {
					return fmt.Errorf("No key %s in MapLike[%s]", field, nbt.ToString(compound))
				}
			}
			entries, err := holderSetFromNBT(value)
			if err != nil {
				return err
			}
			if _, isString := value.(nbt.String); isString && strings.HasPrefix(entries[0], "#") {
				tag := qualifiedID(entries[0][1:])
				if _, ok := registries.TagData[registry.Identifier][tag]; !ok {
					return fmt.Errorf("Missing tag: '%s' in '%s'", tag, registry.Identifier)
				}
				entries[0] = "#" + tag
			} else {
				for i, entry := range entries {
					entries[i] = qualifiedID(entry)
					if registry.Get(entries[i]) < 0 {
						return fmt.Errorf("Failed to get element %s from registry %s", entries[i], registry.Identifier)
					}
				}
			}
			return writeHolderSet(w, registry.Identifier, entries, registry.Get)
		})
}

// customModelDataNBT renders CustomModelData; empty lists are omitted like
// vanilla's optionalFieldOf(name, List.of()).
func customModelDataNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	result := nbt.Compound{}
	readList := func(field string, elementType byte, read func() (nbt.Tag, error)) error {
		count, err := r.ReadVarInt()
		if err != nil {
			return err
		}
		if count < 0 {
			return fmt.Errorf("invalid %s count %d", field, count)
		}
		if count == 0 {
			return nil
		}
		list := nbt.List{ElementType: elementType, Elements: make([]nbt.Tag, 0, count)}
		for range count {
			element, err := read()
			if err != nil {
				return err
			}
			list.Elements = append(list.Elements, element)
		}
		result[field] = list
		return nil
	}
	if err := readList("floats", nbt.TagFloat, func() (nbt.Tag, error) {
		v, err := r.ReadFloat32()
		return nbt.Float(v), err
	}); err != nil {
		return nil, err
	}
	if err := readList("flags", nbt.TagByte, func() (nbt.Tag, error) {
		v, err := r.ReadBool()
		return nbtBool(bool(v)), err
	}); err != nil {
		return nil, err
	}
	if err := readList("strings", nbt.TagString, func() (nbt.Tag, error) {
		v, err := r.ReadString(maxStringLen)
		return nbt.String(v), err
	}); err != nil {
		return nil, err
	}
	if err := readList("colors", nbt.TagInt, func() (nbt.Tag, error) {
		v, err := r.ReadInt32()
		return nbt.Int(v), err
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func writeCustomModelDataNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	compound, ok := value.(nbt.Compound)
	if !ok {
		return fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	fields := [4]string{"floats", "flags", "strings", "colors"}
	var lists [4][]nbt.Tag
	for i, field := range fields {
		if element, present := compound[field]; present {
			elements, err := nbtListElements(element)
			if err != nil {
				return fmt.Errorf("%s: %w", field, err)
			}
			lists[i] = elements
		}
	}
	w.WriteVarInt(ns.VarInt(len(lists[0])))
	for _, element := range lists[0] {
		number, ok := numericNBT(element)
		if !ok {
			return fmt.Errorf("floats: Not a number: %v", element)
		}
		w.WriteFloat32(ns.Float32(number))
	}
	w.WriteVarInt(ns.VarInt(len(lists[1])))
	for _, element := range lists[1] {
		number, ok := numericNBT(element)
		if !ok {
			return fmt.Errorf("flags: Not a boolean: %v", element)
		}
		w.WriteBool(number != 0)
	}
	w.WriteVarInt(ns.VarInt(len(lists[2])))
	for _, element := range lists[2] {
		text, ok := element.(nbt.String)
		if !ok {
			return fmt.Errorf("strings: Not a string")
		}
		w.WriteString(ns.String(text))
	}
	w.WriteVarInt(ns.VarInt(len(lists[3])))
	for _, element := range lists[3] {
		color, err := rgbColorFromNBT(element)
		if err != nil {
			return fmt.Errorf("colors: %w", err)
		}
		w.WriteInt32(ns.Int32(color))
	}
	return nil
}

// nbtListElements returns the elements of a list or typed array, as NbtOps streams them.
func nbtListElements(value nbt.Tag) ([]nbt.Tag, error) {
	switch value := value.(type) {
	case nbt.List:
		return value.Elements, nil
	case nbt.ByteArray:
		result := make([]nbt.Tag, len(value))
		for i, v := range value {
			result[i] = nbt.Byte(int8(v))
		}
		return result, nil
	case nbt.IntArray:
		result := make([]nbt.Tag, len(value))
		for i, v := range value {
			result[i] = nbt.Int(v)
		}
		return result, nil
	case nbt.LongArray:
		result := make([]nbt.Tag, len(value))
		for i, v := range value {
			result[i] = nbt.Long(v)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("Not a list: %s", nbt.ToString(value))
	}
}

func numericNBT(value nbt.Tag) (float64, bool) {
	switch value.(type) {
	case nbt.Byte, nbt.Short, nbt.Int, nbt.Long, nbt.Float, nbt.Double:
		return floatValue(value), true
	}
	return 0, false
}

// rgbColorFromNBT decodes ExtraCodecs.RGB_COLOR_CODEC: an int, or an [r, g, b]
// float vector packed as an opaque ARGB color.
func rgbColorFromNBT(value nbt.Tag) (int32, error) {
	switch value.(type) {
	case nbt.Byte, nbt.Short, nbt.Int, nbt.Long:
		return intValue(value), nil
	}
	elements, err := nbtListElements(value)
	if err != nil {
		return 0, fmt.Errorf("Not a number or vector: %v", value)
	}
	if len(elements) != 3 {
		return 0, fmt.Errorf("Input is not a list of 3 elements")
	}
	color := uint32(0xFF000000)
	for i, element := range elements {
		channel, ok := numericNBT(element)
		if !ok {
			return 0, fmt.Errorf("Not a number: %v", element)
		}
		color |= uint32(int32(math.Floor(float64(float32(channel)*255)))&0xFF) << (16 - 8*i)
	}
	return int32(color), nil
}
