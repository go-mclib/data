package items_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/data/registries"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

const testSound = "minecraft:entity.generic.drink"

// applyToStone applies a one-component NBT patch to a stone stack.
func applyToStone(t *testing.T, name string, value nbt.Tag) (ns.Slot, error) {
	t.Helper()
	return items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{name: value})
}

// roundTripNBT applies value to stone, re-decodes the encoded slot and
// returns the rendered component NBT.
func roundTripNBT(t *testing.T, name string, value nbt.Tag) nbt.Tag {
	t.Helper()
	slot, err := applyToStone(t, name, value)
	if err != nil {
		t.Fatalf("%s: ApplyNBTComponents: %v", name, err)
	}
	if _, err := items.FromSlot(slot); err != nil {
		t.Fatalf("%s: FromSlot: %v", name, err)
	}
	rendered, ok := items.ComponentsToNBT(slot)[name]
	if !ok {
		t.Fatalf("%s missing from ComponentsToNBT", name)
	}
	return rendered
}

func expectRoundTrip(t *testing.T, name string, input, want nbt.Tag) {
	t.Helper()
	if got := roundTripNBT(t, name, input); !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %s\nwant %s", name, nbt.ToString(got), nbt.ToString(want))
	}
}

func expectRejected(t *testing.T, name string, cases map[string]nbt.Tag, wantErr map[string]string) {
	t.Helper()
	for label, value := range cases {
		_, err := applyToStone(t, name, value)
		if err == nil {
			t.Errorf("%s %s: accepted %s", name, label, nbt.ToString(value))
			continue
		}
		if want := wantErr[label]; want != "" && !strings.Contains(err.Error(), want) {
			t.Errorf("%s %s: error %q, want %q", name, label, err, want)
		}
	}
}

// expectWire decodes a vanilla STREAM_CODEC payload through the slot decoder
// and checks the passthrough bytes and rendered NBT.
func expectWire(t *testing.T, id int32, payload []byte, want nbt.Tag) {
	t.Helper()
	slot, err := decodeSlot(slotWithComponent(items.ID("minecraft:stone"), id, payload))
	if err != nil {
		t.Fatalf("component %d: decode: %v", id, err)
	}
	if len(slot.Components.Add) != 1 || !bytes.Equal(slot.Components.Add[0].Data, payload) {
		t.Fatalf("component %d: decoded data = %+v, want % x", id, slot.Components.Add, payload)
	}
	name := "minecraft:" + componentName(id)
	if got := items.ComponentsToNBT(slot)[name]; !reflect.DeepEqual(got, want) {
		t.Errorf("%s from wire:\n got %s\nwant %s", name, nbt.ToString(got), nbt.ToString(want))
	}
}

func componentName(id int32) string {
	switch id {
	case items.ComponentPiercingWeapon:
		return "piercing_weapon"
	case items.ComponentKineticWeapon:
		return "kinetic_weapon"
	case items.ComponentLodestoneTracker:
		return "lodestone_tracker"
	case items.ComponentBees:
		return "bees"
	}
	return ""
}

func TestWeaponBeesBridgesSupported(t *testing.T) {
	for _, name := range []string{"minecraft:piercing_weapon", "minecraft:kinetic_weapon", "minecraft:lodestone_tracker", "minecraft:bees"} {
		if !items.SupportsNBTComponent(name) {
			t.Errorf("%s has no NBT bridge", name)
		}
	}
}

func TestPiercingWeaponNBT(t *testing.T) {
	const name = "minecraft:piercing_weapon"
	// defaults are omitted
	expectRoundTrip(t, name, nbt.Compound{}, nbt.Compound{})
	expectRoundTrip(t, name, nbt.Compound{"deals_knockback": nbt.Byte(1), "dismounts": nbt.Byte(0)}, nbt.Compound{})
	full := nbt.Compound{
		"deals_knockback": nbt.Byte(0), "dismounts": nbt.Byte(1),
		"sound":     nbt.String(testSound),
		"hit_sound": nbt.Compound{"sound_id": nbt.String("minecraft:custom.hit"), "range": nbt.Float(8)},
	}
	expectRoundTrip(t, name, full, full)
	// alternative forms: any numeric boolean, unqualified sound id, direct sound without range
	expectRoundTrip(t, name,
		nbt.Compound{"deals_knockback": nbt.Int(0), "dismounts": nbt.Short(3), "sound": nbt.String("entity.generic.drink"), "hit_sound": nbt.Compound{"sound_id": nbt.String("custom.hit")}},
		nbt.Compound{"deals_knockback": nbt.Byte(0), "dismounts": nbt.Byte(1), "sound": nbt.String(testSound), "hit_sound": nbt.Compound{"sound_id": nbt.String("minecraft:custom.hit")}})

	expectRejected(t, name, map[string]nbt.Tag{
		"not a map":     nbt.Int(1),
		"string bool":   nbt.Compound{"dismounts": nbt.String("yes")},
		"unknown sound": nbt.Compound{"sound": nbt.String("minecraft:no.such.sound")},
		"bad sound id":  nbt.Compound{"hit_sound": nbt.String("Bad Sound")},
		"no sound_id":   nbt.Compound{"sound": nbt.Compound{"range": nbt.Float(1)}},
	}, map[string]string{"not a map": "Not a map", "string bool": "Not a number", "bad sound id": "Not a valid resource location", "no sound_id": "No key sound_id"})

	w := ns.NewWriter()
	w.WriteBool(false) // deals knockback
	w.WriteBool(true)  // dismounts
	w.WriteBool(false) // no sound
	w.WriteBool(true)  // hit sound
	w.WriteVarInt(0)   // direct
	w.WriteString("minecraft:custom.hit")
	w.WriteBool(false)
	expectWire(t, items.ComponentPiercingWeapon, w.Bytes(), nbt.Compound{
		"deals_knockback": nbt.Byte(0), "dismounts": nbt.Byte(1), "hit_sound": nbt.Compound{"sound_id": nbt.String("minecraft:custom.hit")},
	})
}

func TestKineticWeaponNBT(t *testing.T) {
	const name = "minecraft:kinetic_weapon"
	expectRoundTrip(t, name, nbt.Compound{}, nbt.Compound{})
	expectRoundTrip(t, name, nbt.Compound{
		"contact_cooldown_ticks": nbt.Int(10), "delay_ticks": nbt.Int(0), "forward_movement": nbt.Float(0), "damage_multiplier": nbt.Float(1),
		"damage_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(5), "min_speed": nbt.Float(0), "min_relative_speed": nbt.Float(0)},
	}, nbt.Compound{"damage_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(5)}})
	full := nbt.Compound{
		"contact_cooldown_ticks": nbt.Int(4), "delay_ticks": nbt.Int(13),
		"dismount_conditions":  nbt.Compound{"max_duration_ticks": nbt.Int(100), "min_speed": nbt.Float(14)},
		"knockback_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(200), "min_speed": nbt.Float(5.1), "min_relative_speed": nbt.Float(2)},
		"damage_conditions":    nbt.Compound{"max_duration_ticks": nbt.Int(300), "min_relative_speed": nbt.Float(4.6)},
		"forward_movement":     nbt.Float(0.38), "damage_multiplier": nbt.Float(0.82),
		"sound": nbt.String(testSound), "hit_sound": nbt.String(testSound),
	}
	expectRoundTrip(t, name, full, full)
	// -0.0 differs from the 0.0 default under Float.equals; doubles/ints are accepted numbers
	expectRoundTrip(t, name,
		nbt.Compound{"forward_movement": nbt.Float(float32(negZero())), "damage_multiplier": nbt.Double(2), "delay_ticks": nbt.Long(3)},
		nbt.Compound{"forward_movement": nbt.Float(float32(negZero())), "damage_multiplier": nbt.Float(2), "delay_ticks": nbt.Int(3)})

	expectRejected(t, name, map[string]nbt.Tag{
		"negative cooldown":  nbt.Compound{"contact_cooldown_ticks": nbt.Int(-1)},
		"negative delay":     nbt.Compound{"delay_ticks": nbt.Int(-2)},
		"missing max":        nbt.Compound{"damage_conditions": nbt.Compound{"min_speed": nbt.Float(1)}},
		"negative max":       nbt.Compound{"knockback_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(-3)}},
		"condition not map":  nbt.Compound{"dismount_conditions": nbt.Int(1)},
		"string float":       nbt.Compound{"forward_movement": nbt.String("fast")},
		"unknown hit sound":  nbt.Compound{"hit_sound": nbt.String("minecraft:no.such.sound")},
		"string cooldown":    nbt.Compound{"contact_cooldown_ticks": nbt.String("1")},
		"condition bad type": nbt.Compound{"damage_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(1), "min_speed": nbt.String("x")}},
	}, map[string]string{
		"negative cooldown": "Value must be non-negative: -1", "negative delay": "Value must be non-negative: -2",
		"missing max": "No key max_duration_ticks", "negative max": "Value must be non-negative: -3", "condition not map": "Not a map",
		"string float": "Not a number",
	})

	w := ns.NewWriter()
	w.WriteVarInt(4)  // contact cooldown
	w.WriteVarInt(13) // delay
	w.WriteBool(false)
	w.WriteBool(true) // knockback conditions
	w.WriteVarInt(200)
	w.WriteFloat32(5)
	w.WriteFloat32(0)
	w.WriteBool(false)
	w.WriteFloat32(0)   // forward movement
	w.WriteFloat32(1.5) // damage multiplier
	w.WriteBool(false)
	w.WriteBool(false)
	expectWire(t, items.ComponentKineticWeapon, w.Bytes(), nbt.Compound{
		"contact_cooldown_ticks": nbt.Int(4), "delay_ticks": nbt.Int(13),
		"knockback_conditions": nbt.Compound{"max_duration_ticks": nbt.Int(200), "min_speed": nbt.Float(5)},
		"damage_multiplier":    nbt.Float(1.5),
	})
}

func negZero() float64 {
	zero := 0.0
	return -zero
}

func TestLodestoneTrackerNBT(t *testing.T) {
	const name = "minecraft:lodestone_tracker"
	expectRoundTrip(t, name, nbt.Compound{}, nbt.Compound{})
	expectRoundTrip(t, name, nbt.Compound{"tracked": nbt.Byte(1)}, nbt.Compound{})
	full := nbt.Compound{
		"target":  nbt.Compound{"dimension": nbt.String("minecraft:the_nether"), "pos": nbt.IntArray{-120, 64, 3000}},
		"tracked": nbt.Byte(0),
	}
	expectRoundTrip(t, name, full, full)
	// unqualified dimension and a list of numbers for the BlockPos int stream
	expectRoundTrip(t, name,
		nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("overworld"), "pos": nbt.List{ElementType: nbt.TagInt, Elements: []nbt.Tag{nbt.Int(1), nbt.Int(-2), nbt.Int(3)}}}},
		nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("minecraft:overworld"), "pos": nbt.IntArray{1, -2, 3}}})

	expectRejected(t, name, map[string]nbt.Tag{
		"missing dimension": nbt.Compound{"target": nbt.Compound{"pos": nbt.IntArray{0, 0, 0}}},
		"missing pos":       nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("minecraft:overworld")}},
		"short pos":         nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("minecraft:overworld"), "pos": nbt.IntArray{1, 2}}},
		"long pos":          nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("minecraft:overworld"), "pos": nbt.IntArray{1, 2, 3, 4}}},
		"bad dimension":     nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("Over World"), "pos": nbt.IntArray{1, 2, 3}}},
		"pos not list":      nbt.Compound{"target": nbt.Compound{"dimension": nbt.String("minecraft:overworld"), "pos": nbt.Int(1)}},
		"string tracked":    nbt.Compound{"tracked": nbt.String("false")},
	}, map[string]string{
		"missing dimension": "No key dimension", "missing pos": "No key pos", "short pos": "Input is not a list of 3 ints",
		"long pos": "Input is not a list of 3 ints", "bad dimension": "Not a valid resource location", "pos not list": "Not a list",
	})

	w := ns.NewWriter()
	w.WriteBool(true)
	w.WriteString("minecraft:the_end")
	w.WritePosition(ns.Position{X: 7, Y: -64, Z: -9})
	w.WriteBool(true)
	expectWire(t, items.ComponentLodestoneTracker, w.Bytes(), nbt.Compound{
		"target": nbt.Compound{"dimension": nbt.String("minecraft:the_end"), "pos": nbt.IntArray{7, -64, -9}},
	})
}

func TestBeesNBT(t *testing.T) {
	const name = "minecraft:bees"
	empty := nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{}}
	expectRoundTrip(t, name, nbt.List{}, empty)
	bees := nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{
		nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:bee"), "HasNectar": nbt.Byte(1)}, "ticks_in_hive": nbt.Int(20), "min_ticks_in_hive": nbt.Int(2400)},
		nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:bee")}, "ticks_in_hive": nbt.Int(-5), "min_ticks_in_hive": nbt.Int(600)},
	}}
	expectRoundTrip(t, name, bees, bees)

	expectRejected(t, name, map[string]nbt.Tag{
		"not a list":       nbt.Compound{},
		"missing ticks":    nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:bee")}, "min_ticks_in_hive": nbt.Int(1)}}},
		"missing data":     nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nbt.Compound{"ticks_in_hive": nbt.Int(1), "min_ticks_in_hive": nbt.Int(1)}}},
		"unknown entity":   nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:nope")}, "ticks_in_hive": nbt.Int(1), "min_ticks_in_hive": nbt.Int(1)}}},
		"string ticks":     nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:bee")}, "ticks_in_hive": nbt.String("1"), "min_ticks_in_hive": nbt.Int(1)}}},
		"occupant not map": nbt.List{ElementType: nbt.TagInt, Elements: []nbt.Tag{nbt.Int(1)}},
	}, map[string]string{"not a list": "Not a list", "missing ticks": "No key ticks_in_hive", "missing data": "No key entity_data", "string ticks": "Not a number", "occupant not map": "Not a map"})

	w := ns.NewWriter()
	w.WriteVarInt(1)
	w.WriteVarInt(ns.VarInt(registries.EntityType.Get("minecraft:bee")))
	if err := w.WriteNBT(nbt.Compound{"Age": nbt.Int(0)}); err != nil {
		t.Fatal(err)
	}
	w.WriteVarInt(3)
	w.WriteVarInt(600)
	expectWire(t, items.ComponentBees, w.Bytes(), nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{
		nbt.Compound{"entity_data": nbt.Compound{"id": nbt.String("minecraft:bee"), "Age": nbt.Int(0)}, "ticks_in_hive": nbt.Int(3), "min_ticks_in_hive": nbt.Int(600)},
	}})
}
