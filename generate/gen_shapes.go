package main

import (
	"cmp"
	"fmt"
	"maps"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// mcdumpState is one block state of mcdump/blocks.json.
type mcdumpState struct {
	ID    int32 `json:"id"`
	Shape int   `json:"shape"`
	// OutlineShape is getShape with an empty collision context; with
	// OutlineOffset it is stored without the block's getOffset(pos).
	OutlineShape  int  `json:"outlineShape"`
	OutlineOffset bool `json:"outlineOffset"`
	// CollisionBaseShape is the collision shape without getOffset(pos) for
	// states whose collision shape moves with it (bamboo, dripstone).
	CollisionBaseShape  *int  `json:"collisionBaseShape"`
	Replaceable         bool  `json:"replaceable"`
	IgniteOdds          uint8 `json:"igniteOdds"`
	BurnOdds            uint8 `json:"burnOdds"`
	BlocksMotion        bool  `json:"blocksMotion"`
	BlocksFluidFlow     bool  `json:"blocksFluidFlow"`
	LargeCollisionShape bool  `json:"largeCollisionShape"`
	Suffocating         bool  `json:"suffocating"`
	Solid               bool  `json:"solid"`
	SolidRender         bool  `json:"solidRender"`
	SturdyFaces         uint8 `json:"sturdyFaces"`
	LandPathfindable    bool  `json:"landPathfindable"`
	RigidTop            bool  `json:"rigidTop"`  // UP face sturdy for SupportType.RIGID
	CenterTop           bool  `json:"centerTop"` // UP face sturdy for SupportType.CENTER
	FluidKind           uint8 `json:"fluidKind"`
	FluidAmount         uint8 `json:"fluidAmount"`
	FluidFalling        bool  `json:"fluidFalling"`
	LightEmission       uint8 `json:"lightEmission"`
	LightDampening      uint8 `json:"lightDampening"`
	MapColor            uint8 `json:"mapColor"`
	RedstoneConductor   bool  `json:"redstoneConductor"`
	PushReaction        uint8 `json:"pushReaction"` // getPistonPushReaction ordinal
	// CloneItem and CloneItemWithData are getCloneItemStack without a block
	// entity (plain and includeData) as ItemStack.CODEC SNBT, "" when empty.
	CloneItem         string `json:"cloneItem"`
	CloneItemWithData string `json:"cloneItemWithData"`
	SoundType         int    `json:"soundType"` // index into mcdumpBlocks.SoundTypes
}

// mcdumpBlock is one block of mcdump/blocks.json.
type mcdumpBlock struct {
	ProtocolID          int32         `json:"protocolId"`
	Hardness            float64       `json:"hardness"`
	ExplosionResistance float64       `json:"explosionResistance"`
	RequiresTool        bool          `json:"requiresTool"`
	Friction            float64       `json:"friction"`
	States              []mcdumpState `json:"states"`
	// PropertyKinds maps each state property to "int", "bool" or "enum"
	// (its vanilla Property subclass).
	PropertyKinds   map[string]string `json:"propertyKinds"`
	HasBlockEntity  bool              `json:"hasBlockEntity"`
	BlockEntityType string            `json:"blockEntityType"` // "" without one
	LootTable       string            `json:"lootTable"`       // "" for noLootTable blocks
	Instrument      string            `json:"instrument"`      // BlockBehaviour.Properties.instrument serialized name
	// OffsetType is BlockBehaviour.Properties.offsetType (0 NONE, 1 XZ,
	// 2 XYZ) with the block's maximum offsets.
	OffsetType          uint8   `json:"offsetType"`
	MaxHorizontalOffset float32 `json:"maxHorizontalOffset"`
	MaxVerticalOffset   float32 `json:"maxVerticalOffset"`
}

// mcdumpBlocks is mcdump/blocks.json, loaded once and shared by the block
// generators.
type mcdumpBlocks struct {
	Blocks           map[string]mcdumpBlock `json:"blocks"`
	Shapes           [][][]float64          `json:"shapes"`           // shape -> list of [minX,minY,minZ,maxX,maxY,maxZ]
	ShapeCoordinates [][][]float64          `json:"shapeCoordinates"` // shape -> axis X/Y/Z -> voxel planes
	// SoundTypes are the deduped BlockState.getSoundType values as [volume,
	// pitch, break, step, place, hit, fall].
	SoundTypes [][]any `json:"soundTypes"`
	// BlockEntityComponentKeys maps each block entity type to the keys its
	// removeComponentsFromTag discards.
	BlockEntityComponentKeys map[string][]string `json:"blockEntityComponentKeys"`
}

// states returns every block state ordered by state ID, so generated tables
// (including the interned shape order) do not depend on map iteration.
func (d *mcdumpBlocks) states() []mcdumpState {
	var states []mcdumpState
	for _, block := range d.Blocks {
		states = append(states, block.States...)
	}
	slices.SortFunc(states, func(a, b mcdumpState) int { return cmp.Compare(a.ID, b.ID) })
	for i, state := range states {
		if state.ID != int32(i) {
			panic(fmt.Sprintf("mcdump block states are not contiguous: state %d at index %d", state.ID, i))
		}
	}
	return states
}

// Bit layouts of the generated block shape tables; emitted as constants so
// blocks/shapes.go reads them by name.
const (
	flagBlocksMotion = 1 << iota
	flagLargeCollisionShape
	flagSuffocating
	flagFullBlock
	flagBlocksFluidFlow
	flagSolid
	flagSolidRender
	flagRedstoneConductor
)

// sturdyFaces bits above the six directions: the UP face for the stricter
// support types.
const (
	sturdyRigidTop  = 1 << 6
	sturdyCenterTop = 1 << 7
)

const (
	fluidKindMask    = 3
	fluidAmountShift = 2
	fluidAmountMask  = 15
	fluidFalling     = 1 << 6
)

// generateBlockShapes emits a compact shapes table + state->shape index from
// the game's collision shapes, plus per-state collision flags, sturdy faces
// and fluid states. Shape index 0 is always the empty shape so
// HasCollision/IsFullBlock stay valid.
func generateBlockShapes(dump *mcdumpBlocks, states []mcdumpState, outPath string) {
	// re-intern shapes with the empty shape pinned at index 0.
	compact := [][][]float64{{}}
	coordinates := [][][]float64{{nil, nil, nil}}
	indexByKey := map[string]int{}
	intern := func(aabbs, coords [][]float64) int {
		if len(aabbs) == 0 {
			return 0
		}
		key := shapeKey(aabbs) + ";" + shapeKey(coords)
		if i, ok := indexByKey[key]; ok {
			return i
		}
		i := len(compact)
		compact = append(compact, aabbs)
		coordinates = append(coordinates, coords)
		indexByKey[key] = i
		return i
	}

	shapeByState := make([]uint16, len(states))
	collisionFlags := make([]uint8, len(states))
	sturdyFaces := make([]uint8, len(states))
	fluidStates := make([]uint8, len(states))
	for _, s := range states {
		shapeByState[s.ID] = uint16(intern(dump.Shapes[s.Shape], dump.ShapeCoordinates[s.Shape]))
		var flags uint8
		if s.BlocksMotion {
			flags |= flagBlocksMotion
		}
		if s.LargeCollisionShape {
			flags |= flagLargeCollisionShape
		}
		if s.Suffocating {
			flags |= flagSuffocating
		}
		if isFullBlockShape(dump.Shapes[s.Shape]) {
			flags |= flagFullBlock
		}
		if s.BlocksFluidFlow {
			flags |= flagBlocksFluidFlow
		}
		if s.Solid {
			flags |= flagSolid
		}
		if s.SolidRender {
			flags |= flagSolidRender
		}
		if s.RedstoneConductor {
			flags |= flagRedstoneConductor
		}
		collisionFlags[s.ID] = flags
		sturdyFaces[s.ID] = s.SturdyFaces
		if s.RigidTop {
			sturdyFaces[s.ID] |= sturdyRigidTop
		}
		if s.CenterTop {
			sturdyFaces[s.ID] |= sturdyCenterTop
		}
		fluidStates[s.ID] = s.FluidKind | s.FluidAmount<<fluidAmountShift
		if s.FluidFalling {
			fluidStates[s.ID] |= fluidFalling
		}
	}
	// outline shapes and the shapes that move with BlockState.getOffset,
	// interned after the collision shapes so their indices stay stable
	outlineByState := make([]uint16, len(states))
	outlineOffset := map[int32]bool{}
	collisionBase := map[int32]int{}
	for _, s := range states {
		outlineByState[s.ID] = uint16(intern(dump.Shapes[s.OutlineShape], dump.ShapeCoordinates[s.OutlineShape]))
		if s.OutlineOffset {
			outlineOffset[s.ID] = true
		}
		if s.CollisionBaseShape != nil {
			collisionBase[s.ID] = intern(dump.Shapes[*s.CollisionBaseShape], dump.ShapeCoordinates[*s.CollisionBaseShape])
		}
	}
	checkMinCount("block shape states", len(shapeByState), 1000)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))

	sb.WriteString("// collisionFlags bits.\nconst (\n")
	fmt.Fprintf(&sb, "\tflagBlocksMotion = %d\n", flagBlocksMotion)
	fmt.Fprintf(&sb, "\tflagLargeCollisionShape = %d\n", flagLargeCollisionShape)
	fmt.Fprintf(&sb, "\tflagSuffocating = %d\n", flagSuffocating)
	fmt.Fprintf(&sb, "\tflagFullBlock = %d\n", flagFullBlock)
	fmt.Fprintf(&sb, "\tflagBlocksFluidFlow = %d\n", flagBlocksFluidFlow)
	fmt.Fprintf(&sb, "\tflagSolid = %d\n", flagSolid)
	fmt.Fprintf(&sb, "\tflagSolidRender = %d\n", flagSolidRender)
	fmt.Fprintf(&sb, "\tflagRedstoneConductor = %d\n", flagRedstoneConductor)
	sb.WriteString(")\n\n")
	sb.WriteString("// sturdyFaces bits beyond the six directions.\nconst (\n")
	fmt.Fprintf(&sb, "\tsturdyRigidTop = %d\n", sturdyRigidTop)
	fmt.Fprintf(&sb, "\tsturdyCenterTop = %d\n", sturdyCenterTop)
	sb.WriteString(")\n\n")
	sb.WriteString("// fluidStates layout: kind | amount<<fluidAmountShift | fluidFalling.\nconst (\n")
	fmt.Fprintf(&sb, "\tfluidKindMask = %d\n", fluidKindMask)
	fmt.Fprintf(&sb, "\tfluidAmountShift = %d\n", fluidAmountShift)
	fmt.Fprintf(&sb, "\tfluidAmountMask = %d\n", fluidAmountMask)
	fmt.Fprintf(&sb, "\tfluidFalling = %d\n", fluidFalling)
	sb.WriteString(")\n\n")

	fmt.Fprintf(&sb, "// shapes contains %d unique collision and outline shapes (shape 0 is empty).\n", len(compact))
	sb.WriteString("var shapes = [...][]AABB{\n")
	for _, shape := range compact {
		if len(shape) == 0 {
			sb.WriteString("\t{},\n")
			continue
		}
		sb.WriteString("\t{")
		for j, aabb := range shape {
			if j > 0 {
				sb.WriteString(", ")
			}
			fmt.Fprintf(&sb, "{MinX: %s, MinY: %s, MinZ: %s, MaxX: %s, MaxY: %s, MaxZ: %s}",
				formatFloat(aabb[0]), formatFloat(aabb[1]), formatFloat(aabb[2]),
				formatFloat(aabb[3]), formatFloat(aabb[4]), formatFloat(aabb[5]))
		}
		sb.WriteString("},\n")
	}
	sb.WriteString("}\n\n")
	sb.WriteString("var shapeCoordinates = [...][3][]float64{\n")
	for _, axes := range coordinates {
		sb.WriteString("\t{")
		for _, coords := range axes {
			sb.WriteString("{")
			for _, coord := range coords {
				sb.WriteString(formatFloat(coord))
				sb.WriteByte(',')
			}
			sb.WriteString("},")
		}
		sb.WriteString("},\n")
	}
	sb.WriteString("}\n\n")

	fmt.Fprintf(&sb, "// shapeByState maps each of %d block state IDs to a shape index.\n", len(shapeByState))
	sb.WriteString("var shapeByState = [...]uint16{\n\t")
	for i, idx := range shapeByState {
		if i > 0 && i%20 == 0 {
			sb.WriteString("\n\t")
		}
		fmt.Fprintf(&sb, "%d, ", idx)
	}
	sb.WriteString("\n}\n")
	writeUint8Array(&sb, "collisionFlags", collisionFlags)
	writeUint8Array(&sb, "sturdyFaces", sturdyFaces)
	writeUint8Array(&sb, "fluidStates", fluidStates)

	sb.WriteString("\n// outlineByState maps each block state ID to its outline shape index.\n")
	sb.WriteString("var outlineByState = [...]uint16{\n\t")
	for i, idx := range outlineByState {
		if i > 0 && i%20 == 0 {
			sb.WriteString("\n\t")
		}
		fmt.Fprintf(&sb, "%d, ", idx)
	}
	sb.WriteString("\n}\n\n")
	sb.WriteString("// outlineOffsetStates are the states whose outline moves with getOffset.\n")
	sb.WriteString("var outlineOffsetStates = map[int32]bool{\n")
	for _, id := range slices.Sorted(maps.Keys(outlineOffset)) {
		fmt.Fprintf(&sb, "\t%d: true,\n", id)
	}
	sb.WriteString("}\n\n")
	sb.WriteString("// collisionBaseByState is the collision shape index, without getOffset,\n// of the states whose collision shape moves with it.\n")
	sb.WriteString("var collisionBaseByState = map[int32]uint16{\n")
	for _, id := range slices.Sorted(maps.Keys(collisionBase)) {
		fmt.Fprintf(&sb, "\t%d: %d,\n", id, collisionBase[id])
	}
	sb.WriteString("}\n\n")
	type offset struct {
		protocolID int32
		kind       uint8
		maxH, maxV float32
	}
	var offsets []offset
	for _, block := range dump.Blocks {
		if block.OffsetType != 0 {
			offsets = append(offsets, offset{block.ProtocolID, block.OffsetType, block.MaxHorizontalOffset, block.MaxVerticalOffset})
		}
	}
	slices.SortFunc(offsets, func(a, b offset) int { return cmp.Compare(a.protocolID, b.protocolID) })
	sb.WriteString("// blockOffsets is BlockBehaviour.Properties.offsetType per block ID.\n")
	sb.WriteString("var blockOffsets = map[int32]blockOffset{\n")
	for _, o := range offsets {
		fmt.Fprintf(&sb, "\t%d: {kind: %d, maxHorizontal: %s, maxVertical: %s},\n", o.protocolID, o.kind, formatFloat(float64(o.maxH)), formatFloat(float64(o.maxV)))
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("block shapes: %d states, %d unique shapes\n", len(shapeByState), len(compact))
}

// generateBlockSupport emits the per-state fire, map-color, replaceability,
// light and piston push reaction tables plus per-block friction into the
// blocks package.
func generateBlockSupport(dump *mcdumpBlocks, states []mcdumpState, outPath string) {
	igniteOdds := make([]uint8, len(states))
	burnOdds := make([]uint8, len(states))
	mapColors := make([]uint8, len(states))
	lightEmission := make([]uint8, len(states))
	lightDampening := make([]uint8, len(states))
	pushReactions := make([]uint8, len(states))
	replaceable := make([]uint64, (len(states)+63)/64)
	land := make([]uint64, len(replaceable))
	for _, state := range states {
		igniteOdds[state.ID] = state.IgniteOdds
		burnOdds[state.ID] = state.BurnOdds
		mapColors[state.ID] = state.MapColor
		lightEmission[state.ID] = state.LightEmission
		lightDampening[state.ID] = state.LightDampening
		pushReactions[state.ID] = state.PushReaction
		if state.LandPathfindable {
			land[state.ID/64] |= 1 << (state.ID % 64)
		}
		if state.Replaceable {
			replaceable[state.ID/64] |= 1 << (state.ID % 64)
		}
	}

	var maxBlockID int32
	for _, block := range dump.Blocks {
		maxBlockID = max(maxBlockID, block.ProtocolID)
	}
	friction := make([]float64, maxBlockID+1)
	for _, block := range dump.Blocks {
		friction[block.ProtocolID] = block.Friction
	}

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))
	writeUint8Array(&sb, "fireIgniteOdds", igniteOdds)
	writeUint8Array(&sb, "fireBurnOdds", burnOdds)
	writeUint8Array(&sb, "mapColors", mapColors)
	writeUint8Array(&sb, "lightEmission", lightEmission)
	writeUint8Array(&sb, "lightDampening", lightDampening)
	writeUint8Array(&sb, "pushReactions", pushReactions)
	writeUint64Array(&sb, "replaceableStates", replaceable)
	writeUint64Array(&sb, "landPathfindableStates", land)
	sb.WriteString("// blockFriction is indexed by block protocol ID.\n")
	sb.WriteString("var blockFriction = [...]float64{\n\t")
	for i, value := range friction {
		if i > 0 && i%16 == 0 {
			sb.WriteString("\n\t")
		}
		sb.WriteString(formatFloat(value) + ", ")
	}
	sb.WriteString("\n}\n")
	writeFile(outPath, sb.String())
	fmt.Printf("block support: %d flammable, %d replaceable states, %d mapped states, %d light-emitting states\n", countNonzero(igniteOdds), countSetBits(replaceable), countNonzero(mapColors), countNonzero(lightEmission))
}

func writeUint8Array(sb *strings.Builder, name string, values []uint8) {
	sb.WriteString("var " + name + " = [...]uint8{\n\t")
	for i, value := range values {
		if i > 0 && i%32 == 0 {
			sb.WriteString("\n\t")
		}
		fmt.Fprintf(sb, "%d, ", value)
	}
	sb.WriteString("\n}\n\n")
}

func countNonzero(values []uint8) int {
	result := 0
	for _, value := range values {
		if value != 0 {
			result++
		}
	}
	return result
}

func writeUint64Array(sb *strings.Builder, name string, values []uint64) {
	sb.WriteString("var " + name + " = [...]uint64{\n\t")
	for i, value := range values {
		if i > 0 && i%8 == 0 {
			sb.WriteString("\n\t")
		}
		fmt.Fprintf(sb, "0x%x, ", value)
	}
	sb.WriteString("\n}\n\n")
}

func countSetBits(values []uint64) int {
	result := 0
	for _, value := range values {
		result += bits.OnesCount64(value)
	}
	return result
}

func shapeKey(aabbs [][]float64) string {
	var sb strings.Builder
	for _, a := range aabbs {
		for _, v := range a {
			sb.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
			sb.WriteByte(',')
		}
		sb.WriteByte('|')
	}
	return sb.String()
}

func isFullBlockShape(aabbs [][]float64) bool {
	return len(aabbs) == 1 && len(aabbs[0]) == 6 &&
		aabbs[0][0] == 0 && aabbs[0][1] == 0 && aabbs[0][2] == 0 &&
		aabbs[0][3] == 1 && aabbs[0][4] == 1 && aabbs[0][5] == 1
}

func formatFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
