package items_test

import (
	"strings"
	"testing"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func applied(t *testing.T, item string, patch nbt.Compound) ns.Slot {
	t.Helper()
	slot, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID(item)), 1), patch)
	if err != nil {
		t.Fatalf("%s %v: %v", item, patch, err)
	}
	return slot
}

func TestComponentPresenceAndValue(t *testing.T) {
	sword := applied(t, "minecraft:diamond_sword", nil)
	if !items.HasComponent(sword, "minecraft:damage") {
		t.Error("a sword's prototype has damage 0")
	}
	if v, ok := items.ComponentNBT(sword, "minecraft:damage"); !ok || v != nbt.Int(0) {
		t.Errorf("sword damage = %v %v", v, ok)
	}
	if v, ok := items.ComponentNBT(sword, "minecraft:max_stack_size"); !ok || v != nbt.Int(1) {
		t.Errorf("sword max_stack_size = %v %v", v, ok)
	}
	stone := applied(t, "minecraft:stone", nil)
	if items.HasComponent(stone, "minecraft:damage") {
		t.Error("stone has no damage")
	}
	if _, ok := items.ComponentNBT(stone, "minecraft:damage"); ok {
		t.Error("stone damage value")
	}
	damaged := applied(t, "minecraft:diamond_sword", nbt.Compound{"minecraft:damage": nbt.Int(5)})
	if v, _ := items.ComponentNBT(damaged, "minecraft:damage"); v != nbt.Int(5) {
		t.Errorf("patched damage = %v", v)
	}
	removed := applied(t, "minecraft:diamond_sword", nbt.Compound{"!minecraft:damage": nbt.Compound{}})
	if items.HasComponent(removed, "minecraft:damage") {
		t.Error("removed damage is absent")
	}
	if items.HasComponent(stone, "minecraft:not_a_component") || items.HasComponent(ns.EmptySlot(), "minecraft:max_stack_size") {
		t.Error("unknown component or empty stack")
	}
}

func TestComponentCodecChecks(t *testing.T) {
	tests := []struct {
		key   string
		value nbt.Tag
		err   string
	}{
		{"minecraft:max_stack_size", nbt.Int(100), "Value must be within range [1;99]: 100"},
		{"minecraft:max_stack_size", nbt.Int(0), "Value must be within range [1;99]: 0"},
		{"minecraft:max_stack_size", nbt.String("a"), "Not a number"},
		{"minecraft:damage", nbt.Int(-1), "Value must be non-negative: -1"},
		{"minecraft:max_damage", nbt.Int(0), "Value must be positive: 0"},
		{"minecraft:repair_cost", nbt.Int(-2), "Value must be non-negative: -2"},
		{"minecraft:ominous_bottle_amplifier", nbt.Int(5), "Value must be within range [0;4]: 5"},
		{"minecraft:rarity", nbt.String("foo"), "Unknown element name: foo"},
		{"minecraft:enchantments", nbt.Compound{"minecraft:foo": nbt.Int(1)}, `Failed to get element minecraft:foo from registry minecraft:enchantment missed input: {"minecraft:foo":1}`},
		{"minecraft:enchantments", nbt.Compound{"sharpness": nbt.Int(256)}, "Value 256 outside of range [1:255] missed input: {sharpness:256}"},
		{"minecraft:food", nbt.Compound{"nutrition": nbt.Int(1)}, "No key saturation in MapLike"},
		{"minecraft:food", nbt.Compound{"nutrition": nbt.Int(-1), "saturation": nbt.Float(1)}, "Value must be non-negative: -1"},
	}
	for _, tt := range tests {
		_, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{tt.key: tt.value})
		if err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%s=%v: %v, want %q", tt.key, tt.value, err, tt.err)
		}
	}

	// byte values read as ints; enchantment ids default to minecraft
	slot := applied(t, "minecraft:stone", nbt.Compound{"minecraft:max_stack_size": nbt.Byte(16), "minecraft:enchantments": nbt.Compound{"sharpness": nbt.Byte(3)}})
	got := items.ComponentsToNBT(slot)
	if got["minecraft:max_stack_size"] != nbt.Int(16) || nbt.ToString(got["minecraft:enchantments"]) != `{"minecraft:sharpness":3}` {
		t.Errorf("normalized = %s", nbt.ToString(got))
	}
}

func TestFoodOmitsDefaults(t *testing.T) {
	slot := applied(t, "minecraft:stone", nbt.Compound{"minecraft:food": nbt.Compound{"nutrition": nbt.Int(4), "saturation": nbt.Float(1.2)}})
	if got := nbt.ToString(items.ComponentsToNBT(slot)["minecraft:food"]); got != "{nutrition:4,saturation:1.2f}" {
		t.Errorf("food = %s", got)
	}
	slot = applied(t, "minecraft:stone", nbt.Compound{"minecraft:food": nbt.Compound{"nutrition": nbt.Int(4), "saturation": nbt.Float(1.2), "can_always_eat": nbt.Byte(1)}})
	if got := nbt.ToString(items.ComponentsToNBT(slot)["minecraft:food"]); !strings.Contains(got, "can_always_eat:1b") {
		t.Errorf("food = %s", got)
	}
}
