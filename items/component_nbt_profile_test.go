package items_test

import (
	"testing"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// applyRoundTrip applies a single component to stone, sends the stack over
// the wire and renders it back to NBT.
func profileApplyRoundTrip(t *testing.T, component string, value nbt.Tag) (nbt.Tag, ns.Slot) {
	t.Helper()
	slot, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{component: value})
	if err != nil {
		t.Fatalf("%s %s: %v", component, nbt.ToString(value), err)
	}
	w := ns.NewWriter()
	if err := w.WriteSlot(slot); err != nil {
		t.Fatalf("WriteSlot: %v", err)
	}
	decoded, err := ns.NewReader(w.Bytes()).ReadSlot(items.Decoder())
	if err != nil {
		t.Fatalf("ReadSlot: %v", err)
	}
	rendered, ok := items.ComponentsToNBT(decoded)[component]
	if !ok {
		t.Fatalf("%s missing from rendered NBT", component)
	}
	return rendered, decoded
}

func profileExpectNBT(t *testing.T, got nbt.Tag, want string) {
	t.Helper()
	wantTag, err := nbt.Parse(want)
	if err != nil {
		t.Fatalf("parse %s: %v", want, err)
	}
	if nbt.ToString(got) != nbt.ToString(wantTag) {
		t.Fatalf("got %s, want %s", nbt.ToString(got), nbt.ToString(wantTag))
	}
}

func profileExpectRejected(t *testing.T, component string, values ...nbt.Tag) {
	t.Helper()
	for _, value := range values {
		if _, err := items.ApplyNBTComponents(ns.NewSlot(ns.VarInt(items.ID("minecraft:stone")), 1), nbt.Compound{component: value}); err == nil {
			t.Errorf("%s accepted %s", component, nbt.ToString(value))
		}
	}
}

func profileParse(t *testing.T, snbt string) nbt.Tag {
	t.Helper()
	tag, err := nbt.Parse(snbt)
	if err != nil {
		t.Fatalf("parse %s: %v", snbt, err)
	}
	return tag
}

func TestProfileNBTBridge(t *testing.T) {
	for _, name := range []string{"minecraft:profile", "minecraft:can_break", "minecraft:can_place_on"} {
		if !items.SupportsNBTComponent(name) {
			t.Errorf("%s has no NBT bridge", name)
		}
	}

	// a bare name and a name-only compound both become a dynamic name profile
	got, _ := profileApplyRoundTrip(t, "minecraft:profile", nbt.String("Notch"))
	profileExpectNBT(t, got, `{name:"Notch"}`)
	got, _ = profileApplyRoundTrip(t, "minecraft:profile", profileParse(t, `{name:"Notch",properties:[]}`))
	profileExpectNBT(t, got, `{name:"Notch"}`)

	// id + name is a complete GameProfile; skin patch ids are namespaced
	got, _ = profileApplyRoundTrip(t, "minecraft:profile", profileParse(t,
		`{id:[I;1,2,3,4],name:"Steve",properties:[{name:"textures",value:"abc",signature:"sig"},{name:"x",value:"y"}],texture:"skins/a",cape:"custom:c",model:"slim"}`))
	profileExpectNBT(t, got,
		`{id:[I;1,2,3,4],name:"Steve",properties:[{name:"textures",value:"abc",signature:"sig"},{name:"x",value:"y"}],texture:"minecraft:skins/a",cape:"custom:c",model:"slim"}`)

	// id only with the legacy property map form; written back as a list
	got, _ = profileApplyRoundTrip(t, "minecraft:profile", profileParse(t, `{id:[I;-1,0,0,7],properties:{textures:["v1","v2"]},model:"wide",elytra:"e"}`))
	profileExpectNBT(t, got,
		`{id:[I;-1,0,0,7],properties:[{name:"textures",value:"v1"},{name:"textures",value:"v2"}],model:"wide",elytra:"minecraft:e"}`)

	// a list of ints is an accepted UUID int stream
	got, _ = profileApplyRoundTrip(t, "minecraft:profile", profileParse(t, `{id:[1,2,3,4]}`))
	profileExpectNBT(t, got, `{id:[I;1,2,3,4]}`)

	// empty compound: an empty static profile
	got, _ = profileApplyRoundTrip(t, "minecraft:profile", nbt.Compound{})
	profileExpectNBT(t, got, `{}`)

	tooMany := nbt.List{ElementType: nbt.TagCompound}
	for range 17 {
		tooMany.Elements = append(tooMany.Elements, profileParse(t, `{name:"a",value:"b"}`))
	}
	profileExpectRejected(t, "minecraft:profile",
		nbt.String("ThisNameIsWayTooLong"),
		nbt.String("bad name"),
		nbt.Int(1),
		profileParse(t, `{name:"bad name"}`),
		profileParse(t, `{name:1}`),
		profileParse(t, `{id:[I;1,2,3]}`),
		profileParse(t, `{id:"00000000-0000-0000-0000-000000000000"}`),
		profileParse(t, `{name:"a",model:"huge"}`),
		profileParse(t, `{name:"a",texture:"Bad Id"}`),
		profileParse(t, `{name:"a",properties:[{name:"textures"}]}`),
		profileParse(t, `{name:"a",properties:{textures:"v"}}`),
		nbt.Compound{"name": nbt.String("a"), "properties": tooMany},
	)
}

func TestAdventurePredicateNBTBridge(t *testing.T) {
	for _, component := range []string{"minecraft:can_break", "minecraft:can_place_on"} {
		// a single predicate is written bare; ids and state ranges survive
		got, slot := profileApplyRoundTrip(t, component, profileParse(t, `{blocks:"stone",state:{facing:"north",age:{min:"1"}}}`))
		profileExpectNBT(t, got, `{blocks:"minecraft:stone",state:{facing:"north",age:{min:"1"}}}`)
		var id int32 = items.ComponentCanBreak
		if component == "minecraft:can_place_on" {
			id = items.ComponentCanPlaceOn
		}
		predicates, ok := items.BlockPredicates(slot, id)
		if !ok || len(predicates) != 1 || len(predicates[0].Properties) != 2 {
			t.Fatalf("%s: parsed predicates %+v", component, predicates)
		}
	}

	// a single-element list collapses to the bare predicate (compactListCodec)
	got, _ := profileApplyRoundTrip(t, "minecraft:can_break", profileParse(t, `[{blocks:["stone"]}]`))
	profileExpectNBT(t, got, `{blocks:"minecraft:stone"}`)

	// lists stay lists; tags, id lists, ranges and nbt (SNBT string or compound)
	got, _ = profileApplyRoundTrip(t, "minecraft:can_break", profileParse(t,
		`[{blocks:"#logs",state:{axis:{min:"x",max:"y"}}},{blocks:["stone","minecraft:dirt"],nbt:{Items:[]}},{nbt:"{CustomName:\"a\"}"},{}]`))
	profileExpectNBT(t, got,
		`[{blocks:"#minecraft:logs",state:{axis:{min:"x",max:"y"}}},{blocks:["minecraft:stone","minecraft:dirt"],nbt:"{Items:[]}"},{nbt:"{CustomName:\"a\"}"},{}]`)

	// component matchers: exact components and partial predicates, including
	// a vanilla-shaped any-value check (component type with a {} value)
	got, slot := profileApplyRoundTrip(t, "minecraft:can_place_on", profileParse(t,
		`{blocks:"chest",components:{"minecraft:damage":3},predicates:{custom_data:"{a:1b}","minecraft:custom_name":{}}}`))
	profileExpectNBT(t, got,
		`{blocks:"minecraft:chest",components:{"minecraft:damage":3},predicates:{"minecraft:custom_data":"{a:1b}","minecraft:custom_name":{}}}`)
	predicates, ok := items.BlockPredicates(slot, items.ComponentCanPlaceOn)
	if !ok || len(predicates) != 1 || !predicates[0].HasComponents {
		t.Fatalf("component matchers not parsed: %+v", predicates)
	}

	profileExpectRejected(t, "minecraft:can_break",
		nbt.List{ElementType: nbt.TagCompound},
		nbt.String("stone"),
		profileParse(t, `{blocks:"not_a_block"}`),
		profileParse(t, `{blocks:"#not_a_tag"}`),
		profileParse(t, `{blocks:["#logs"]}`),
		profileParse(t, `{blocks:1}`),
		profileParse(t, `{state:{age:1}}`),
		profileParse(t, `{state:{age:{min:1}}}`),
		profileParse(t, `{state:"age"}`),
		profileParse(t, `{nbt:"[1,2]"}`),
		profileParse(t, `{nbt:"{unclosed"}`),
		profileParse(t, `{components:{"minecraft:not_a_component":1}}`),
		profileParse(t, `{components:{"minecraft:damage":"x"}}`),
		profileParse(t, `{predicates:{"minecraft:not_a_predicate":{}}}`),
		profileParse(t, `{predicates:{"minecraft:custom_name":1}}`),
		profileParse(t, `["stone"]`),
	)
}
