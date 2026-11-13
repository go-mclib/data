package items_test

import (
	"testing"

	"github.com/go-mclib/data/items"
)

func TestSpawnEgg(t *testing.T) {
	if id, ok := items.SpawnEgg("minecraft:pig"); !ok || items.Name(id) != "minecraft:pig_spawn_egg" {
		t.Errorf("SpawnEgg(pig) = %d (%s), %v", id, items.Name(id), ok)
	}
	if _, ok := items.SpawnEgg("minecraft:minecart"); ok {
		t.Error("minecart has a spawn egg")
	}
}
