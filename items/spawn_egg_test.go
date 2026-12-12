package items_test

import (
	"testing"

	"github.com/go-mclib/data/items"
)

func TestSpawnEgg(t *testing.T) {
	if id, ok := items.SpawnEgg("minecraft:pig"); !ok || items.Name(id) != "minecraft:pig_spawn_egg" {
		t.Errorf("SpawnEgg(pig) = %d (%s), %v", id, items.Name(id), ok)
	}
	if id, ok := items.SpawnEgg("minecraft:minecart"); !ok || items.Name(id) != "minecraft:minecart" {
		t.Errorf("SpawnEgg(minecart) = %d (%s), %v", id, items.Name(id), ok)
	}
	if _, ok := items.SpawnEgg("minecraft:player"); ok {
		t.Error("player has a spawning item")
	}
}
