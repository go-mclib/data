package entities

// Tracking is how the server tracks an entity type for clients (EntityType
// clientTrackingRange, updateInterval and trackDeltas, used by
// ChunkMap.addEntity and ServerEntity).
type Tracking struct {
	Range          int32 // client tracking range in chunks
	UpdateInterval int32 // ticks between movement syncs; 0 for none (UpdateInterval.NEVER)
	TrackDeltas    bool  // velocity changes are synced with movement
	// SteppedPaths: movement is sent as per-tick position steps
	// (SteppedInterpolationTracker; living entities except shulkers).
	SteppedPaths bool
}

// TrackingOf returns the tracking settings of an entity type protocol id;
// the zero value for an unknown id.
func TrackingOf(typeID int32) Tracking {
	if typeID < 0 || int(typeID) >= len(tracking) {
		return Tracking{}
	}
	return tracking[typeID]
}
