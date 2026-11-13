package blocks_test

import (
	"testing"

	"github.com/go-mclib/data/blocks"
)

func TestBlockIDLookup(t *testing.T) {
	names := []string{
		"minecraft:air",
		"minecraft:stone",
		"minecraft:dirt",
		"minecraft:oak_planks",
		"minecraft:diamond_block",
		"minecraft:iron_block",
		"minecraft:gold_block",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			id := blocks.ID(name)
			if id < 0 {
				t.Fatalf("BlockID(%q) = %d, want >= 0", name, id)
			}
			if got := blocks.Name(id); got != name {
				t.Errorf("BlockName(%d) = %q, want %q", id, got, name)
			}
		})
	}
}

func TestBlockIDNotFound(t *testing.T) {
	if got := blocks.ID("minecraft:nonexistent_block"); got != -1 {
		t.Errorf("BlockID for nonexistent block = %d, want -1", got)
	}
	if got := blocks.Name(-999); got != "" {
		t.Errorf("BlockName for invalid ID = %q, want empty string", got)
	}
}

func TestSolidFlags(t *testing.T) {
	for _, c := range []struct {
		block              string
		solid, solidRender bool
	}{
		{"minecraft:stone", true, true},
		{"minecraft:glass", true, false},
		{"minecraft:oak_sign", true, false},
		{"minecraft:air", false, false},
		{"minecraft:short_grass", false, false},
	} {
		state := blocks.DefaultStateID(blocks.ID(c.block))
		if blocks.IsSolid(state) != c.solid || blocks.IsSolidRender(state) != c.solidRender {
			t.Errorf("%s: solid %v solidRender %v, want %v %v", c.block, blocks.IsSolid(state), blocks.IsSolidRender(state), c.solid, c.solidRender)
		}
	}
}
