package entities_test

import (
	"testing"

	"github.com/go-mclib/data/entities"
	"github.com/go-mclib/data/registries"
)

func TestTrackingOf(t *testing.T) {
	for name, want := range map[string]entities.Tracking{
		"minecraft:player":   {Range: 32, UpdateInterval: 2, SteppedPaths: true},
		"minecraft:pig":      {Range: 10, UpdateInterval: 3, TrackDeltas: true, SteppedPaths: true},
		"minecraft:shulker":  {Range: 10, UpdateInterval: 3, TrackDeltas: true},
		"minecraft:item":     {Range: 6, UpdateInterval: 20, TrackDeltas: true},
		"minecraft:painting": {Range: 10},
	} {
		if got := entities.TrackingOf(registries.EntityType.Get(name)); got != want {
			t.Errorf("TrackingOf(%s) = %+v, want %+v", name, got, want)
		}
	}
	if got := entities.TrackingOf(-1); got != (entities.Tracking{}) {
		t.Errorf("unknown type = %+v", got)
	}
}
