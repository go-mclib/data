package items

import (
	"sync"

	"github.com/go-mclib/data/registries"
)

// spawnEggs maps entity types to the first item, in registry order, whose
// default entity_data names them.
var spawnEggs = sync.OnceValue(func() map[string]int32 {
	eggs := map[string]int32{}
	for id := range int32(registries.Item.Size()) {
		if c := defaultComponents[id]; c != nil && c.EntityData != nil {
			if _, seen := eggs[c.EntityData.Type]; !seen {
				eggs[c.EntityData.Type] = id
			}
		}
	}
	return eggs
})

// SpawnEgg is SpawnEggItem.byId: the item whose default entity_data spawns
// entityType; false when there is none.
func SpawnEgg(entityType string) (int32, bool) {
	id, ok := spawnEggs()[entityType]
	return id, ok
}
