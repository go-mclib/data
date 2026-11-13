package blocks

// AABB is an axis-aligned bounding box in block-local coordinates (typically 0.0–1.0).
type AABB struct {
	MinX, MinY, MinZ float64
	MaxX, MaxY, MaxZ float64
}

// CollisionShape returns the collision AABBs for a block state ID.
// Returns nil for invalid state IDs or blocks with no collision (air, etc.).
func CollisionShape(stateID int32) []AABB {
	if stateID < 0 || int(stateID) >= len(shapeByState) {
		return nil
	}
	return shapes[shapeByState[stateID]]
}

// HasCollision reports whether the given block state has any collision geometry.
func HasCollision(stateID int32) bool {
	if stateID < 0 || int(stateID) >= len(shapeByState) {
		return false
	}
	return shapeByState[stateID] != 0
}

// IsFullBlock reports whether the given block state is a full 1x1x1 collision block.
func IsFullBlock(stateID int32) bool {
	if stateID < 0 || int(stateID) >= len(shapeByState) {
		return false
	}
	return collisionFlags[stateID]&flagFullBlock != 0
}

// IsSolid is BlockState.isSolid (the legacy "solid" flag: forced, or a large
// or full-height collision shape).
func IsSolid(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagSolid != 0
}

// IsSolidRender is BlockState.isSolidRender: the occlusion shape is a full block.
func IsSolidRender(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagSolidRender != 0
}

// IsRedstoneConductor is BlockState.isRedstoneConductor without a level
// (EmptyBlockGetter at the origin).
func IsRedstoneConductor(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagRedstoneConductor != 0
}

// CollisionCoordinates returns the original voxel grid planes for axis 0/1/2
// (X/Y/Z), retaining internal planes relevant to clipping an initial overlap.
func CollisionCoordinates(stateID int32, axis int) []float64 {
	if stateID < 0 || int(stateID) >= len(shapeByState) || axis < 0 || axis > 2 {
		return nil
	}
	return shapeCoordinates[shapeByState[stateID]][axis]
}

// BlocksMotion reports membership in the vanilla blocks_motion tag.
// It is not interchangeable with collision geometry or fluid-flow blocking.
func BlocksMotion(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagBlocksMotion != 0
}

// BlocksFluidFlow reports membership in the vanilla blocks_fluid_flow tag.
func BlocksFluidFlow(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagBlocksFluidFlow != 0
}

// HasLargeCollisionShape reports whether collision geometry can leave its block cell.
func HasLargeCollisionShape(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagLargeCollisionShape != 0
}

// IsSuffocating is the vanilla suffocation predicate, not merely a solid shape.
func IsSuffocating(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(collisionFlags) && collisionFlags[stateID]&flagSuffocating != 0
}

// Vanilla direction IDs (Direction.get3DDataValue) for IsFaceSturdy.
const (
	DirectionDown = iota
	DirectionUp
	DirectionNorth
	DirectionSouth
	DirectionWest
	DirectionEast
)

// IsFaceSturdy reports whether the state's face in the given vanilla direction
// (DirectionDown … DirectionEast) is sturdy.
func IsFaceSturdy(stateID int32, direction int) bool {
	return stateID >= 0 && int(stateID) < len(sturdyFaces) && direction >= 0 && direction < 6 &&
		sturdyFaces[stateID]&(1<<direction) != 0
}

// IsTopRigid is BlockState.isFaceSturdy(UP, SupportType.RIGID).
func IsTopRigid(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(sturdyFaces) && sturdyFaces[stateID]&sturdyRigidTop != 0
}

// IsTopCenter is BlockState.isFaceSturdy(UP, SupportType.CENTER).
func IsTopCenter(stateID int32) bool {
	return stateID >= 0 && int(stateID) < len(sturdyFaces) && sturdyFaces[stateID]&sturdyCenterTop != 0
}

// FluidState returns the contained fluid: kind 0 empty, 1 water, 2 lava,
// amount in eighths, and the falling property. Waterlogged blocks are included.
func FluidState(stateID int32) (kind uint8, amount uint8, falling bool) {
	if stateID < 0 || int(stateID) >= len(fluidStates) {
		return 0, 0, false
	}
	state := fluidStates[stateID]
	return state & fluidKindMask, (state >> fluidAmountShift) & fluidAmountMask, state&fluidFalling != 0
}

// blockOffset is BlockBehaviour.Properties.offsetType (1 XZ, 2 XYZ) with
// the block's getMaxHorizontalOffset and getMaxVerticalOffset.
type blockOffset struct {
	kind                       uint8
	maxHorizontal, maxVertical float32
}

// Offset is BlockState.getOffset at (x, z) (the offset function ignores y):
// the position-seeded nudge of flowers, grass, bamboo and the like.
func Offset(stateID int32, x, z int) (dx, dy, dz float64) {
	offset, ok := blockOffsets[StateBlockID(stateID)]
	if !ok {
		return 0, 0, 0
	}
	seed := blockSeed(int32(x), 0, int32(z))
	maxH := float64(offset.maxHorizontal)
	dx = max(-maxH, min(maxH, (float64(float32(seed&15)/15)-0.5)*0.5))
	dz = max(-maxH, min(maxH, (float64(float32(seed>>8&15)/15)-0.5)*0.5))
	if offset.kind == 2 {
		dy = (float64(float32(seed>>4&15)/15) - 1) * float64(offset.maxVertical)
	}
	return dx, dy, dz
}

// blockSeed is Mth.getSeed(x, y, z) with Java's int overflow in x * 3129871.
func blockSeed(x, y, z int32) int64 {
	seed := int64(x*3129871) ^ int64(z)*116129781 ^ int64(y)
	seed = seed*seed*42317861 + seed*11
	return seed >> 16
}

// CollisionShapeAt is BlockState.getCollisionShape at a position: the
// collision boxes, moved by getOffset for blocks whose collision follows it
// (bamboo, pointed dripstone). CollisionShape is the shape at the origin.
func CollisionShapeAt(stateID int32, x, y, z int) []AABB {
	base, ok := collisionBaseByState[stateID]
	if !ok {
		return CollisionShape(stateID)
	}
	return moved(shapes[base], stateID, x, z)
}

// OutlineShape is BlockState.getShape with an empty collision context at a
// position (ClipContext.Block.OUTLINE): the outline boxes, moved by
// getOffset for blocks whose shape follows it (flowers, bamboo, dripstone).
func OutlineShape(stateID int32, x, y, z int) []AABB {
	if stateID < 0 || int(stateID) >= len(outlineByState) {
		return nil
	}
	shape := shapes[outlineByState[stateID]]
	if !outlineOffsetStates[stateID] {
		return shape
	}
	return moved(shape, stateID, x, z)
}

func moved(shape []AABB, stateID int32, x, z int) []AABB {
	dx, dy, dz := Offset(stateID, x, z)
	out := make([]AABB, len(shape))
	for i, box := range shape {
		out[i] = AABB{box.MinX + dx, box.MinY + dy, box.MinZ + dz, box.MaxX + dx, box.MaxY + dy, box.MaxZ + dz}
	}
	return out
}
