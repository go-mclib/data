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
