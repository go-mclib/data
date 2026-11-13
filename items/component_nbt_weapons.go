package items

import (
	"errors"
	"fmt"
	"math"

	"github.com/go-mclib/data/registries"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

var _ = registerNBTBridges(func() map[int32]nbtBridge {
	return map[int32]nbtBridge{
		ComponentPiercingWeapon:   wireBridge(piercingWeaponNBT, writePiercingWeaponNBT),
		ComponentKineticWeapon:    wireBridge(kineticWeaponNBT, writeKineticWeaponNBT),
		ComponentLodestoneTracker: wireBridge(lodestoneTrackerNBT, writeLodestoneTrackerNBT),
		ComponentBees:             wireBridge(beesNBT, writeBeesNBT),
	}
})

// piercingWeaponNBT is PiercingWeapon.CODEC over its STREAM_CODEC payload.
func piercingWeaponNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	dealsKnockback, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	dismounts, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	result := nbt.Compound{}
	if !dealsKnockback { // optionalFieldOf("deals_knockback", true)
		result["deals_knockback"] = nbtBool(false)
	}
	if dismounts { // optionalFieldOf("dismounts", false)
		result["dismounts"] = nbtBool(true)
	}
	if err := readOptionalSoundNBT(r, result, "sound"); err != nil {
		return nil, err
	}
	if err := readOptionalSoundNBT(r, result, "hit_sound"); err != nil {
		return nil, err
	}
	return result, nil
}

func writePiercingWeaponNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	compound, err := codecMap(value)
	if err != nil {
		return err
	}
	dealsKnockback, err := optionalCodecBool(compound, "deals_knockback", true)
	if err != nil {
		return err
	}
	dismounts, err := optionalCodecBool(compound, "dismounts", false)
	if err != nil {
		return err
	}
	w.WriteBool(ns.Boolean(dealsKnockback))
	w.WriteBool(ns.Boolean(dismounts))
	if err := writeOptionalSoundNBT(w, compound, "sound"); err != nil {
		return err
	}
	return writeOptionalSoundNBT(w, compound, "hit_sound")
}

// kineticWeaponConditions are KineticWeapon's optional Condition fields in
// STREAM_CODEC order.
var kineticWeaponConditions = [3]string{"dismount_conditions", "knockback_conditions", "damage_conditions"}

// kineticWeaponNBT is KineticWeapon.CODEC over its STREAM_CODEC payload.
func kineticWeaponNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	contactCooldown, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	delay, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	result := nbt.Compound{}
	if contactCooldown != 10 {
		result["contact_cooldown_ticks"] = nbt.Int(contactCooldown)
	}
	if delay != 0 {
		result["delay_ticks"] = nbt.Int(delay)
	}
	for _, key := range kineticWeaponConditions {
		present, err := r.ReadBool()
		if err != nil {
			return nil, err
		}
		if !present {
			continue
		}
		maxDuration, err := r.ReadVarInt()
		if err != nil {
			return nil, err
		}
		minSpeed, err := r.ReadFloat32()
		if err != nil {
			return nil, err
		}
		minRelativeSpeed, err := r.ReadFloat32()
		if err != nil {
			return nil, err
		}
		condition := nbt.Compound{"max_duration_ticks": nbt.Int(maxDuration)}
		putOptionalFloat(condition, "min_speed", float32(minSpeed), 0)
		putOptionalFloat(condition, "min_relative_speed", float32(minRelativeSpeed), 0)
		result[key] = condition
	}
	forwardMovement, err := r.ReadFloat32()
	if err != nil {
		return nil, err
	}
	damageMultiplier, err := r.ReadFloat32()
	if err != nil {
		return nil, err
	}
	putOptionalFloat(result, "forward_movement", float32(forwardMovement), 0)
	putOptionalFloat(result, "damage_multiplier", float32(damageMultiplier), 1)
	if err := readOptionalSoundNBT(r, result, "sound"); err != nil {
		return nil, err
	}
	if err := readOptionalSoundNBT(r, result, "hit_sound"); err != nil {
		return nil, err
	}
	return result, nil
}

func writeKineticWeaponNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	compound, err := codecMap(value)
	if err != nil {
		return err
	}
	contactCooldown, err := optionalNonNegativeInt(compound, "contact_cooldown_ticks", 10)
	if err != nil {
		return err
	}
	delay, err := optionalNonNegativeInt(compound, "delay_ticks", 0)
	if err != nil {
		return err
	}
	type condition struct {
		maxDuration                int32
		minSpeed, minRelativeSpeed float32
	}
	var conditions [len(kineticWeaponConditions)]*condition
	for i, key := range kineticWeaponConditions {
		raw, present := compound[key]
		if !present {
			continue
		}
		conditionMap, err := codecMap(raw)
		if err != nil {
			return err
		}
		maxRaw, present := conditionMap["max_duration_ticks"]
		if !present {
			return noKeyError("max_duration_ticks", conditionMap)
		}
		maxDuration, err := codecInt(maxRaw)
		if err != nil {
			return err
		}
		if msg := nonNegativeInt(maxDuration); msg != "" {
			return errors.New(msg)
		}
		minSpeed, err := optionalCodecFloat(conditionMap, "min_speed", 0)
		if err != nil {
			return err
		}
		minRelativeSpeed, err := optionalCodecFloat(conditionMap, "min_relative_speed", 0)
		if err != nil {
			return err
		}
		conditions[i] = &condition{maxDuration, minSpeed, minRelativeSpeed}
	}
	forwardMovement, err := optionalCodecFloat(compound, "forward_movement", 0)
	if err != nil {
		return err
	}
	damageMultiplier, err := optionalCodecFloat(compound, "damage_multiplier", 1)
	if err != nil {
		return err
	}
	// validate both sounds before writing any of the payload's tail
	sounds := ns.NewWriter()
	if err := writeOptionalSoundNBT(sounds, compound, "sound"); err != nil {
		return err
	}
	if err := writeOptionalSoundNBT(sounds, compound, "hit_sound"); err != nil {
		return err
	}

	w.WriteVarInt(ns.VarInt(contactCooldown))
	w.WriteVarInt(ns.VarInt(delay))
	for _, c := range conditions {
		w.WriteBool(c != nil)
		if c != nil {
			w.WriteVarInt(ns.VarInt(c.maxDuration))
			w.WriteFloat32(ns.Float32(c.minSpeed))
			w.WriteFloat32(ns.Float32(c.minRelativeSpeed))
		}
	}
	w.WriteFloat32(ns.Float32(forwardMovement))
	w.WriteFloat32(ns.Float32(damageMultiplier))
	w.Write(sounds.Bytes())
	return nil
}

// lodestoneTrackerNBT is LodestoneTracker.CODEC over its STREAM_CODEC
// payload: GlobalPos.CODEC is {dimension, pos: [I; x, y, z]}.
func lodestoneTrackerNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	hasTarget, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	result := nbt.Compound{}
	if hasTarget {
		dimension, err := r.ReadString(maxStringLen)
		if err != nil {
			return nil, err
		}
		pos, err := r.ReadPosition()
		if err != nil {
			return nil, err
		}
		result["target"] = nbt.Compound{
			"dimension": nbt.String(dimension),
			"pos":       nbt.IntArray{int32(pos.X), int32(pos.Y), int32(pos.Z)},
		}
	}
	tracked, err := r.ReadBool()
	if err != nil {
		return nil, err
	}
	if !tracked { // optionalFieldOf("tracked", true)
		result["tracked"] = nbtBool(false)
	}
	return result, nil
}

func writeLodestoneTrackerNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	compound, err := codecMap(value)
	if err != nil {
		return err
	}
	var dimension string
	var pos ns.Position
	raw, hasTarget := compound["target"]
	if hasTarget {
		if dimension, pos, err = globalPosFromNBT(raw); err != nil {
			return err
		}
	}
	tracked, err := optionalCodecBool(compound, "tracked", true)
	if err != nil {
		return err
	}
	w.WriteBool(ns.Boolean(hasTarget))
	if hasTarget {
		if err := w.WriteString(ns.String(dimension)); err != nil {
			return err
		}
		if err := w.WritePosition(pos); err != nil {
			return err
		}
	}
	w.WriteBool(ns.Boolean(tracked))
	return nil
}

// globalPosFromNBT is GlobalPos.CODEC: a dimension identifier and a
// BlockPos.CODEC int stream of exactly three ints.
func globalPosFromNBT(value nbt.Tag) (string, ns.Position, error) {
	compound, err := codecMap(value)
	if err != nil {
		return "", ns.Position{}, err
	}
	for _, key := range []string{"dimension", "pos"} {
		if _, present := compound[key]; !present {
			return "", ns.Position{}, noKeyError(key, compound)
		}
	}
	rawDimension, ok := compound["dimension"].(nbt.String)
	if !ok {
		return "", ns.Position{}, fmt.Errorf("Not a string")
	}
	dimension, valid := identifierOf(string(rawDimension))
	if !valid {
		return "", ns.Position{}, fmt.Errorf("Not a valid resource location: %s", rawDimension)
	}
	ints, err := codecIntStream(compound["pos"])
	if err != nil {
		return "", ns.Position{}, err
	}
	if len(ints) != 3 {
		return "", ns.Position{}, errors.New("Input is not a list of 3 ints")
	}
	return dimension, ns.Position{X: int(ints[0]), Y: int(ints[1]), Z: int(ints[2])}, nil
}

// codecIntStream is NbtOps.getIntStream: an int array, or any collection
// tag whose elements are all numeric.
func codecIntStream(value nbt.Tag) ([]int32, error) {
	var elements []nbt.Tag
	switch value := value.(type) {
	case nbt.IntArray:
		return value, nil
	case nbt.List:
		elements = value.Elements
	case nbt.ByteArray:
		ints := make([]int32, len(value))
		for i, b := range value {
			ints[i] = int32(int8(b))
		}
		return ints, nil
	case nbt.LongArray:
		ints := make([]int32, len(value))
		for i, l := range value {
			ints[i] = int32(l)
		}
		return ints, nil
	default:
		return nil, fmt.Errorf("Not a list: %s", nbt.ToString(value))
	}
	ints := make([]int32, len(elements))
	for i, element := range elements {
		v, ok := nbt.NumericInt(element)
		if !ok {
			return nil, fmt.Errorf("Some elements are not ints: %s", nbt.ToString(value))
		}
		ints[i] = v
	}
	return ints, nil
}

// beesNBT is Bees.CODEC (BeehiveBlockEntity.Occupant.LIST_CODEC) over its
// STREAM_CODEC payload.
func beesNBT(r *ns.PacketBuffer) (nbt.Tag, error) {
	count, err := r.ReadVarInt()
	if err != nil {
		return nil, err
	}
	if count < 0 {
		return nil, fmt.Errorf("negative list count %d", count)
	}
	list := nbt.List{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, min(int(count), maxPrealloc))}
	for range int(count) {
		entityData, err := typedEntityDataNBTFrom(r, registries.EntityType)
		if err != nil {
			return nil, err
		}
		ticksInHive, err := r.ReadVarInt()
		if err != nil {
			return nil, err
		}
		minTicksInHive, err := r.ReadVarInt()
		if err != nil {
			return nil, err
		}
		list.Elements = append(list.Elements, nbt.Compound{
			"entity_data":       entityData,
			"ticks_in_hive":     nbt.Int(ticksInHive),
			"min_ticks_in_hive": nbt.Int(minTicksInHive),
		})
	}
	return list, nil
}

func writeBeesNBT(w *ns.PacketBuffer, value nbt.Tag) error {
	list, ok := value.(nbt.List)
	if !ok {
		return fmt.Errorf("Not a list: %s", nbt.ToString(value))
	}
	payload := ns.NewWriter()
	for _, element := range list.Elements {
		occupant, err := codecMap(element)
		if err != nil {
			return err
		}
		for _, key := range []string{"entity_data", "ticks_in_hive", "min_ticks_in_hive"} {
			if _, present := occupant[key]; !present {
				return noKeyError(key, occupant)
			}
		}
		ticksInHive, err := codecInt(occupant["ticks_in_hive"])
		if err != nil {
			return err
		}
		minTicksInHive, err := codecInt(occupant["min_ticks_in_hive"])
		if err != nil {
			return err
		}
		if err := writeTypedEntityDataNBT(payload, occupant["entity_data"], registries.EntityType); err != nil {
			return err
		}
		payload.WriteVarInt(ns.VarInt(ticksInHive))
		payload.WriteVarInt(ns.VarInt(minTicksInHive))
	}
	w.WriteVarInt(ns.VarInt(len(list.Elements)))
	w.Write(payload.Bytes())
	return nil
}

// readOptionalSoundNBT renders an optional SoundEvent holder as key, omitted
// when absent.
func readOptionalSoundNBT(r *ns.PacketBuffer, result nbt.Compound, key string) error {
	present, err := r.ReadBool()
	if err != nil || !present {
		return err
	}
	sound, err := soundEventHolderNBT(r)
	if err != nil {
		return err
	}
	result[key] = sound
	return nil
}

// writeOptionalSoundNBT encodes SoundEvent.CODEC's optional key (a registry
// id or a direct {sound_id, range} compound) as an optional wire holder.
func writeOptionalSoundNBT(w *ns.PacketBuffer, compound nbt.Compound, key string) error {
	value, present := compound[key]
	w.WriteBool(ns.Boolean(present))
	if !present {
		return nil
	}
	switch sound := value.(type) {
	case nbt.String:
		name, valid := identifierOf(string(sound))
		if !valid {
			return fmt.Errorf("Not a valid resource location: %s", sound)
		}
		value = nbt.String(name)
	case nbt.Compound:
		raw, ok := sound["sound_id"].(nbt.String)
		if !ok {
			return noKeyError("sound_id", sound)
		}
		name, valid := identifierOf(string(raw))
		if !valid {
			return fmt.Errorf("Not a valid resource location: %s", raw)
		}
		direct := nbt.Compound{"sound_id": nbt.String(name)}
		if rangeTag, hasRange := sound["range"]; hasRange {
			fixedRange, err := codecFloat(rangeTag)
			if err != nil {
				return err
			}
			direct["range"] = nbt.Float(fixedRange)
		}
		value = direct
	}
	return writeSoundEventHolderNBT(w, value)
}

// codecMap is a MapCodec's input check.
func codecMap(value nbt.Tag) (nbt.Compound, error) {
	compound, ok := value.(nbt.Compound)
	if !ok {
		return nil, fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	return compound, nil
}

func noKeyError(key string, compound nbt.Compound) error {
	return fmt.Errorf("No key %s in MapLike[%s]", key, nbt.ToString(compound))
}

// codecFloat is Codec.FLOAT through NbtOps: any numeric tag.
func codecFloat(value nbt.Tag) (float32, error) {
	v, ok := nbt.NumericDouble(value)
	if !ok {
		return 0, errors.New("Not a number")
	}
	if f, isFloat := value.(nbt.Float); isFloat {
		return float32(f), nil
	}
	return float32(v), nil
}

// optionalCodecBool is Codec.BOOL.optionalFieldOf(key, fallback): NbtOps
// reads booleans as a numeric tag's byteValue.
func optionalCodecBool(compound nbt.Compound, key string, fallback bool) (bool, error) {
	value, present := compound[key]
	if !present {
		return fallback, nil
	}
	b, ok := nbt.NumericByte(value)
	if !ok {
		return false, errors.New("Not a number")
	}
	return b != 0, nil
}

// optionalNonNegativeInt is ExtraCodecs.NON_NEGATIVE_INT.optionalFieldOf(key, fallback).
func optionalNonNegativeInt(compound nbt.Compound, key string, fallback int32) (int32, error) {
	value, present := compound[key]
	if !present {
		return fallback, nil
	}
	v, err := codecInt(value)
	if err != nil {
		return 0, err
	}
	if msg := nonNegativeInt(v); msg != "" {
		return 0, errors.New(msg)
	}
	return v, nil
}

// optionalCodecFloat is Codec.FLOAT.optionalFieldOf(key, fallback).
func optionalCodecFloat(compound nbt.Compound, key string, fallback float32) (float32, error) {
	value, present := compound[key]
	if !present {
		return fallback, nil
	}
	return codecFloat(value)
}

// putOptionalFloat writes a Codec.FLOAT optionalFieldOf value unless it
// equals its default by Float.equals (floatToIntBits: -0.0 is kept, NaN
// never equals the non-NaN defaults).
func putOptionalFloat(compound nbt.Compound, key string, value, fallback float32) {
	if math.IsNaN(float64(value)) || math.Float32bits(value) != math.Float32bits(fallback) {
		compound[key] = nbt.Float(value)
	}
}
