package blocks_test

import (
	"slices"
	"testing"

	"github.com/go-mclib/data/blocks"
)

func TestCloneItemStack(t *testing.T) {
	state := func(block string, props map[string]string) int32 {
		id := blocks.StateID(blocks.ID(block), props)
		if id < 0 {
			t.Fatalf("no state %s %v", block, props)
		}
		return id
	}
	for _, tc := range []struct {
		name        string
		state       int32
		includeData bool
		want        string
	}{
		{"default", state("minecraft:stone", nil), false, `{count:1,id:"minecraft:stone"}`},
		{"asItem", state("minecraft:wall_torch", map[string]string{"facing": "east"}), false, `{count:1,id:"minecraft:torch"}`},
		{"empty", state("minecraft:air", nil), false, ""},
		{"portal", state("minecraft:end_portal", nil), true, ""},
		{"crop seed", state("minecraft:wheat", map[string]string{"age": "7"}), false, `{count:1,id:"minecraft:wheat_seeds"}`},
		{"per state", state("minecraft:light", map[string]string{"level": "9", "waterlogged": "false"}), false,
			`{components:{"minecraft:block_state":{level:"9"}},count:1,id:"minecraft:light"}`},
		{"piston head", state("minecraft:piston_head", map[string]string{"facing": "up", "short": "false", "type": "sticky"}), false,
			`{count:1,id:"minecraft:sticky_piston"}`},
		{"beehive plain", state("minecraft:beehive", map[string]string{"facing": "north", "honey_level": "3"}), false, `{count:1,id:"minecraft:beehive"}`},
		{"beehive data", state("minecraft:beehive", map[string]string{"facing": "north", "honey_level": "3"}), true,
			`{components:{"minecraft:block_state":{honey_level:"3"}},count:1,id:"minecraft:beehive"}`},
		{"uniform data", state("minecraft:stone", nil), true, `{count:1,id:"minecraft:stone"}`},
	} {
		if got := blocks.CloneItemStack(tc.state, tc.includeData); got != tc.want {
			t.Errorf("%s: CloneItemStack = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestBlockEntityComponentKeys(t *testing.T) {
	if got := blocks.BlockEntityComponentKeys("minecraft:banner"); !slices.Equal(got, []string{"patterns", "CustomName"}) {
		t.Errorf("banner keys = %v", got)
	}
	if got := blocks.BlockEntityComponentKeys("minecraft:bell"); got != nil {
		t.Errorf("bell keys = %v", got)
	}
}

func TestInstrument(t *testing.T) {
	for block, want := range map[string]string{
		"minecraft:stone": "basedrum", "minecraft:oak_planks": "bass", "minecraft:sand": "snare",
		"minecraft:glass": "hat", "minecraft:gold_block": "bell", "minecraft:air": "harp",
		"minecraft:zombie_head": "zombie",
	} {
		if got := blocks.Instrument(blocks.DefaultStateID(blocks.ID(block))); got != want {
			t.Errorf("Instrument(%s) = %q, want %q", block, got, want)
		}
	}
	if got := blocks.Instrument(-1); got != "" {
		t.Errorf("Instrument(-1) = %q", got)
	}
}

func TestIsRedstoneConductor(t *testing.T) {
	for block, want := range map[string]bool{"minecraft:stone": true, "minecraft:glass": false, "minecraft:redstone_block": false, "minecraft:air": false} {
		if got := blocks.IsRedstoneConductor(blocks.DefaultStateID(blocks.ID(block))); got != want {
			t.Errorf("IsRedstoneConductor(%s) = %v, want %v", block, got, want)
		}
	}
}

func TestPushReaction(t *testing.T) {
	for block, want := range map[string]uint8{
		"minecraft:stone": blocks.PushNormal, "minecraft:obsidian": blocks.PushBlock, "minecraft:torch": blocks.PushDestroy,
		"minecraft:glazed_terracotta": blocks.PushNormal, "minecraft:white_glazed_terracotta": blocks.PushOnly,
	} {
		if blocks.ID(block) < 0 {
			continue
		}
		if got := blocks.PushReaction(blocks.DefaultStateID(blocks.ID(block))); got != want {
			t.Errorf("PushReaction(%s) = %d, want %d", block, got, want)
		}
	}
}

func TestTopSupport(t *testing.T) {
	for _, tc := range []struct {
		block         string
		rigid, center bool
	}{
		{"minecraft:stone", true, true},
		{"minecraft:oak_fence", false, true},
		{"minecraft:hopper", true, false},
		{"minecraft:air", false, false},
	} {
		state := blocks.DefaultStateID(blocks.ID(tc.block))
		if blocks.IsTopRigid(state) != tc.rigid || blocks.IsTopCenter(state) != tc.center {
			t.Errorf("%s: rigid=%v center=%v, want %v %v", tc.block, blocks.IsTopRigid(state), blocks.IsTopCenter(state), tc.rigid, tc.center)
		}
	}
}
