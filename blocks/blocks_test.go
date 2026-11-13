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

// TestOffset compares BlockState.getOffset with values recorded from the
// 26.3 server (XZ and XYZ offset types, clamped maxima, Java int overflow
// in Mth.getSeed).
func TestOffset(t *testing.T) {
	for _, tc := range []struct {
		block      string
		x, z       int
		dx, dy, dz float64
	}{
		{"minecraft:poppy", 0, 0, -0.25, 0.0, -0.25},
		{"minecraft:poppy", 1, 0, 0.11666667461395264, 0.0, -0.01666666567325592},
		{"minecraft:poppy", -5, 7, -0.04999999701976776, 0.0, 0.11666667461395264},
		{"minecraft:poppy", 123456, -98765, -0.0833333283662796, 0.0, -0.25},
		{"minecraft:poppy", 40000000, 3, -0.04999999701976776, 0.0, -0.01666666567325592},
		{"minecraft:poppy", -29999999, 29999999, -0.14999999850988388, 0.0, -0.0833333283662796},
		{"minecraft:short_grass", 0, 0, -0.25, -0.20000000298023224, -0.25},
		{"minecraft:short_grass", 1, 0, 0.11666667461395264, -0.1333333333333333, -0.01666666567325592},
		{"minecraft:short_grass", -5, 7, -0.04999999701976776, -0.18666666875282922, 0.11666667461395264},
		{"minecraft:short_grass", 123456, -98765, -0.0833333283662796, -0.06666666368643437, -0.25},
		{"minecraft:short_grass", 40000000, 3, -0.04999999701976776, 0.0, -0.01666666567325592},
		{"minecraft:short_grass", -29999999, 29999999, -0.14999999850988388, -0.12000000059604643, -0.0833333283662796},
		{"minecraft:pointed_dripstone", 0, 0, -0.125, 0.0, -0.125},
		{"minecraft:pointed_dripstone", 1, 0, 0.11666667461395264, 0.0, -0.01666666567325592},
		{"minecraft:pointed_dripstone", -5, 7, -0.04999999701976776, 0.0, 0.11666667461395264},
		{"minecraft:pointed_dripstone", 123456, -98765, -0.0833333283662796, 0.0, -0.125},
		{"minecraft:pointed_dripstone", 40000000, 3, -0.04999999701976776, 0.0, -0.01666666567325592},
		{"minecraft:pointed_dripstone", -29999999, 29999999, -0.125, 0.0, -0.0833333283662796},
		{"minecraft:small_dripleaf", 0, 0, -0.25, -0.10000000149011612, -0.25},
		{"minecraft:small_dripleaf", 1, 0, 0.11666667461395264, -0.06666666666666665, -0.01666666567325592},
		{"minecraft:small_dripleaf", -5, 7, -0.04999999701976776, -0.09333333437641461, 0.11666667461395264},
		{"minecraft:small_dripleaf", 123456, -98765, -0.0833333283662796, -0.033333331843217184, -0.25},
		{"minecraft:small_dripleaf", 40000000, 3, -0.04999999701976776, 0.0, -0.01666666567325592},
		{"minecraft:small_dripleaf", -29999999, 29999999, -0.14999999850988388, -0.060000000298023215, -0.0833333283662796},
	} {
		dx, dy, dz := blocks.Offset(blocks.DefaultStateID(blocks.ID(tc.block)), tc.x, tc.z)
		if dx != tc.dx || dy != tc.dy || dz != tc.dz {
			t.Errorf("%s at %d,%d: offset (%v, %v, %v), want (%v, %v, %v)", tc.block, tc.x, tc.z, dx, dy, dz, tc.dx, tc.dy, tc.dz)
		}
	}
}

// TestOutlineShapeFollowsOffset checks that a flower's outline moves with
// its offset while short grass keeps its centered outline.
func TestOutlineShapeFollowsOffset(t *testing.T) {
	poppy := blocks.DefaultStateID(blocks.ID("minecraft:poppy"))
	box := blocks.OutlineShape(poppy, 1, 64, 0)[0]
	if box.MinX != 0.3125+0.11666667461395264 || box.MinZ != 0.3125-0.01666666567325592 {
		t.Errorf("poppy outline at 1,0 = %+v", box)
	}
	grass := blocks.DefaultStateID(blocks.ID("minecraft:short_grass"))
	if box := blocks.OutlineShape(grass, 1, 64, 0)[0]; box.MinX != 0.125 || box.MaxY != 0.8125 {
		t.Errorf("short grass outline = %+v", box)
	}
	if len(blocks.CollisionShape(grass)) != 0 || len(blocks.OutlineShape(grass, 0, 0, 0)) != 1 {
		t.Error("short grass has an outline but no collision")
	}
}
