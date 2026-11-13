package entities

// Riding is an entity type's riding data: EntityType.canSerialize (entities
// of noSave types cannot be ridden) and its EntityAttachments points for
// PASSENGER (where passengers sit, by passenger index) and VEHICLE (where it
// sits on a vehicle), unrotated, relative to the entity's position.
type Riding struct {
	CanSerialize bool
	Passengers   [][3]float32
	Vehicle      [][3]float32
}

// RidingOf returns the riding data of an entity type protocol id; the zero
// value for an unknown id.
func RidingOf(typeID int32) Riding {
	if typeID < 0 || int(typeID) >= len(riding) {
		return Riding{}
	}
	return riding[typeID]
}
