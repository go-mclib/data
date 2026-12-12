package items_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/data/registries"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func variantRoundTrip(t *testing.T, component string, input nbt.Tag) nbt.Tag {
	t.Helper()
	slot, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{component: input})
	if err != nil {
		t.Fatalf("%s: apply %v: %v", component, input, err)
	}
	return items.ComponentsToNBT(slot)[component]
}

func expectVariantRejected(t *testing.T, component string, input nbt.Tag, message string) {
	t.Helper()
	_, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{component: input})
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("%s: %v: got error %v, want %q", component, input, err, message)
	}
}

func TestVariantComponentsSupported(t *testing.T) {
	for name := range registries.DataComponentType.Entries() {
		path := name[strings.IndexByte(name, ':')+1:]
		if !strings.Contains(path, "/") {
			continue
		}
		if !items.SupportsNBTComponent(name) {
			t.Errorf("%s has no NBT bridge", name)
		}
	}
	for _, name := range []string{"damage_type", "provides_banner_patterns", "custom_model_data", "damage_resistant", "repairable"} {
		if !items.SupportsNBTComponent("minecraft:" + name) {
			t.Errorf("%s has no NBT bridge", name)
		}
	}
}

func TestHolderVariantComponents(t *testing.T) {
	cases := map[string]string{
		"minecraft:villager/variant":        "minecraft:taiga",
		"minecraft:wolf/variant":            "minecraft:snowy",
		"minecraft:wolf/sound_variant":      "minecraft:angry",
		"minecraft:pig/variant":             "minecraft:cold",
		"minecraft:pig/sound_variant":       "minecraft:mini",
		"minecraft:cow/variant":             "minecraft:warm",
		"minecraft:cow/sound_variant":       "minecraft:moody",
		"minecraft:chicken/variant":         "minecraft:cold",
		"minecraft:chicken/sound_variant":   "minecraft:picky",
		"minecraft:zombie_nautilus/variant": "minecraft:warm",
		"minecraft:frog/variant":            "minecraft:cold",
		"minecraft:cat/variant":             "minecraft:jellie",
		"minecraft:cat/sound_variant":       "minecraft:royal",
		"minecraft:damage_type":             "minecraft:in_fire",
	}
	for component, id := range cases {
		if got := variantRoundTrip(t, component, nbt.String(id)); got != nbt.String(id) {
			t.Errorf("%s: got %v, want %s", component, got, id)
		}
		bare := strings.TrimPrefix(id, "minecraft:")
		if got := variantRoundTrip(t, component, nbt.String(bare)); got != nbt.String(id) {
			t.Errorf("%s bare: got %v, want %s", component, got, id)
		}
		expectVariantRejected(t, component, nbt.String("minecraft:nope"), "Failed to get element minecraft:nope")
		expectVariantRejected(t, component, nbt.Int(1), "Not a string")
	}
}

func TestEnumVariantComponents(t *testing.T) {
	cases := map[string]string{
		"minecraft:fox/variant":       "snow",
		"minecraft:salmon/size":       "large",
		"minecraft:parrot/variant":    "yellow_blue",
		"minecraft:mooshroom/variant": "brown",
		"minecraft:rabbit/variant":    "evil",
		"minecraft:horse/variant":     "dark_brown",
		"minecraft:llama/variant":     "gray",
		"minecraft:wolf/collar":       "light_blue",
		"minecraft:cat/collar":        "magenta",
		"minecraft:sheep/color":       "black",
		"minecraft:shulker/color":     "white",
	}
	for component, name := range cases {
		if got := variantRoundTrip(t, component, nbt.String(name)); got != nbt.String(name) {
			t.Errorf("%s: got %v, want %s", component, got, name)
		}
		expectVariantRejected(t, component, nbt.String("purple_polka"), "Unknown element name: purple_polka")
		expectVariantRejected(t, component, nbt.Int(0), "Not a string")
	}
}

func TestHolderSetComponents(t *testing.T) {
	stringList := func(values ...string) nbt.List {
		list := nbt.List{ElementType: nbt.TagString}
		for _, v := range values {
			list.Elements = append(list.Elements, nbt.String(v))
		}
		return list
	}
	const banner = "minecraft:provides_banner_patterns"
	if got := variantRoundTrip(t, banner, nbt.String("#pattern_item/globe")); got != nbt.String("#minecraft:pattern_item/globe") {
		t.Errorf("banner tag: got %v", got)
	}
	if got := variantRoundTrip(t, banner, stringList("globe")); got != nbt.String("minecraft:globe") {
		t.Errorf("banner single list: got %v", got)
	}
	if got := variantRoundTrip(t, banner, stringList("globe", "minecraft:creeper")); !reflect.DeepEqual(got, stringList("minecraft:globe", "minecraft:creeper")) {
		t.Errorf("banner list: got %v", got)
	}
	expectVariantRejected(t, banner, nbt.String("#minecraft:nope"), "Missing tag: 'minecraft:nope' in 'minecraft:banner_pattern'")
	expectVariantRejected(t, banner, stringList("nope"), "Failed to get element minecraft:nope")

	const resistant = "minecraft:damage_resistant"
	want := nbt.Compound{"types": nbt.String("#minecraft:is_fire")}
	if got := variantRoundTrip(t, resistant, nbt.Compound{"types": nbt.String("#is_fire")}); !reflect.DeepEqual(got, want) {
		t.Errorf("damage_resistant: got %v", got)
	}
	expectVariantRejected(t, resistant, nbt.Compound{}, "No key types")
	expectVariantRejected(t, resistant, nbt.String("#is_fire"), "Not a map")

	const repairable = "minecraft:repairable"
	want = nbt.Compound{"items": stringList("minecraft:diamond", "minecraft:iron_ingot")}
	if got := variantRoundTrip(t, repairable, nbt.Compound{"items": stringList("diamond", "iron_ingot")}); !reflect.DeepEqual(got, want) {
		t.Errorf("repairable: got %v", got)
	}
	want = nbt.Compound{"items": nbt.String("minecraft:diamond")}
	if got := variantRoundTrip(t, repairable, nbt.Compound{"items": nbt.String("diamond")}); !reflect.DeepEqual(got, want) {
		t.Errorf("repairable single: got %v", got)
	}
	want = nbt.Compound{"items": nbt.String("#minecraft:planks")}
	if got := variantRoundTrip(t, repairable, nbt.Compound{"items": nbt.String("#planks")}); !reflect.DeepEqual(got, want) {
		t.Errorf("repairable tag: got %v", got)
	}
	expectVariantRejected(t, repairable, nbt.Compound{"items": nbt.String("not_an_item")}, "Failed to get element")
}

func TestCustomModelDataComponent(t *testing.T) {
	const component = "minecraft:custom_model_data"
	full := nbt.Compound{
		"floats":  nbt.List{ElementType: nbt.TagFloat, Elements: []nbt.Tag{nbt.Float(1.5), nbt.Float(-2)}},
		"flags":   nbt.List{ElementType: nbt.TagByte, Elements: []nbt.Tag{nbt.Byte(1), nbt.Byte(0)}},
		"strings": nbt.List{ElementType: nbt.TagString, Elements: []nbt.Tag{nbt.String("a")}},
		"colors":  nbt.List{ElementType: nbt.TagInt, Elements: []nbt.Tag{nbt.Int(0x123456)}},
	}
	if got := variantRoundTrip(t, component, full); !reflect.DeepEqual(got, full) {
		t.Errorf("full: got %v", got)
	}
	// Empty lists are omitted; an empty compound stays an empty compound.
	if got := variantRoundTrip(t, component, nbt.Compound{"strings": nbt.List{}}); !reflect.DeepEqual(got, nbt.Compound{}) {
		t.Errorf("empty: got %v", got)
	}
	// Alternative forms: typed arrays, ints as floats, a float RGB vector color.
	alt := nbt.Compound{
		"floats": nbt.IntArray{3},
		"flags":  nbt.ByteArray{1},
		"colors": nbt.List{ElementType: nbt.TagList, Elements: []nbt.Tag{
			nbt.List{ElementType: nbt.TagFloat, Elements: []nbt.Tag{nbt.Float(1), nbt.Float(0), nbt.Float(0.5)}},
		}},
	}
	want := nbt.Compound{
		"floats": nbt.List{ElementType: nbt.TagFloat, Elements: []nbt.Tag{nbt.Float(3)}},
		"flags":  nbt.List{ElementType: nbt.TagByte, Elements: []nbt.Tag{nbt.Byte(1)}},
		"colors": nbt.List{ElementType: nbt.TagInt, Elements: []nbt.Tag{nbt.Int(-0xFF81)}},
	}
	if got := variantRoundTrip(t, component, alt); !reflect.DeepEqual(got, want) {
		t.Errorf("alternatives: got %v, want %v", got, want)
	}
	expectVariantRejected(t, component, nbt.String("x"), "Not a map")
	expectVariantRejected(t, component, nbt.Compound{"strings": nbt.List{ElementType: nbt.TagInt, Elements: []nbt.Tag{nbt.Int(1)}}}, "Not a string")
	expectVariantRejected(t, component, nbt.Compound{"colors": nbt.List{ElementType: nbt.TagList, Elements: []nbt.Tag{
		nbt.List{ElementType: nbt.TagFloat, Elements: []nbt.Tag{nbt.Float(1)}}}}}, "list of 3")
	expectVariantRejected(t, component, nbt.Compound{"floats": nbt.String("1")}, "Not a list")
}
