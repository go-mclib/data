package items_test

import (
	"testing"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// A passthrough component set to the item's prototype value is no patch
// entry (PatchedDataComponentMap.set drops values equal to the prototype),
// while any other value is.
func TestPassthroughDefaultsLeaveNoPatch(t *testing.T) {
	chest := ns.NewSlot(ns.VarInt(items.ID("minecraft:chest")), 1)
	empty, err := items.ApplyNBTComponents(chest, nbt.Compound{"minecraft:container": nbt.List{ElementType: nbt.TagCompound}})
	if err != nil {
		t.Fatal(err)
	}
	if len(empty.Components.Add) != 0 || len(empty.Components.Remove) != 0 {
		t.Fatalf("default empty container patched the stack: %+v", empty.Components)
	}
	filled, err := items.ApplyNBTComponents(chest, nbt.Compound{"minecraft:container": nbt.List{ElementType: nbt.TagCompound, Elements: []nbt.Tag{
		nbt.Compound{"slot": nbt.Int(0), "item": nbt.Compound{"id": nbt.String("minecraft:stone"), "count": nbt.Int(1)}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(filled.Components.Add) != 1 {
		t.Fatalf("non-default container not patched: %+v", filled.Components)
	}
	removed, err := items.ApplyNBTComponents(chest, nbt.Compound{"!minecraft:container": nbt.Compound{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed.Components.Remove) != 1 {
		t.Fatalf("removing the default container is not a removal patch: %+v", removed.Components)
	}
}

func TestVehicleEntityDataIsNotASpawnEgg(t *testing.T) {
	for _, vehicle := range []string{"minecraft:oak_boat", "minecraft:chest_minecart"} {
		slot := applied(t, vehicle, nbt.Compound{"minecraft:entity_data": nbt.Compound{"id": nbt.String(vehicle)}})
		if len(slot.Components.Add) != 0 {
			t.Fatalf("%s: redundant entity data patch: %+v", vehicle, slot.Components)
		}
		if data := items.StackSpawnEggEntityData(slot); data != nil {
			t.Fatalf("%s treated as a spawn egg for %s", vehicle, data.Type)
		}
		if data := items.StackEntityData(slot); data == nil || data.Type != vehicle {
			t.Fatalf("%s prototype entity data = %+v", vehicle, data)
		}
		patched := applied(t, vehicle, nbt.Compound{"minecraft:entity_data": nbt.Compound{"id": nbt.String("minecraft:birch_boat")}})
		if data := items.StackEntityData(patched); data == nil || data.Type != "minecraft:birch_boat" {
			t.Fatalf("%s patched entity data = %+v", vehicle, data)
		}
		patched.RemoveComponent(items.ComponentEntityData)
		if data := items.StackEntityData(patched); data != nil {
			t.Fatalf("%s removed entity data = %+v", vehicle, data)
		}
	}
}

func TestEggVariantPrototype(t *testing.T) {
	const key = "minecraft:chicken/variant"
	egg := applied(t, "minecraft:blue_egg", nil)
	if got, ok := items.ComponentNBT(egg, key); !ok || got != nbt.String("minecraft:cold") {
		t.Fatalf("blue egg variant = %v, %v", got, ok)
	}
	same := applied(t, "minecraft:blue_egg", nbt.Compound{key: nbt.String("minecraft:cold")})
	if len(same.Components.Add) != 0 {
		t.Fatalf("redundant variant patch: %+v", same.Components)
	}
}

func TestSilentConsumableOverridesPrototype(t *testing.T) {
	const key = "minecraft:consumable"
	apple := applied(t, "minecraft:apple", nbt.Compound{key: nbt.Compound{"sound": nbt.String("minecraft:entity.generic.eat")}})
	if len(apple.Components.Add) != 0 {
		t.Fatalf("redundant apple patch: %+v", apple.Components)
	}
	silent := applied(t, "minecraft:apple", nbt.Compound{key: nbt.Compound{}})
	if got, ok := items.ComponentNBT(silent, key); !ok || nbt.ToString(got) != "{}" {
		t.Fatalf("silent consumable = %v, %v", got, ok)
	}
}

func TestStackProvidesBannerPatterns(t *testing.T) {
	globe := ns.NewSlot(ns.VarInt(items.ID("minecraft:globe_banner_pattern")), 1)
	patterns, ok := items.StackProvidesBannerPatterns(globe)
	if !ok || len(patterns) != 1 || patterns[0] != "minecraft:globe" {
		t.Fatalf("globe banner pattern provides %v, %v", patterns, ok)
	}
	if _, ok := items.StackProvidesBannerPatterns(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1)); ok {
		t.Fatal("stone provides banner patterns")
	}
}
