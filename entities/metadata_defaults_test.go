package entities

import "testing"

func TestDefaultMetadataMatchesDefinedValues(t *testing.T) {
	pig := DefaultMetadata(TypeID("minecraft:pig"))
	if len(pig) == 0 {
		t.Fatal("no pig defaults")
	}
	for i, entry := range pig {
		if int(entry.Index) != i {
			t.Fatalf("defaults not dense: entry %d has index %d", i, entry.Index)
		}
	}
	// LivingEntity defines DATA_HEALTH_ID as 1.0F; Entity defines air supply 300.
	if got := pig[LivingEntityIndexHealth]; string(got.Data) != string(FloatEntry(LivingEntityIndexHealth, 1).Data) {
		t.Fatalf("pig health default = %x", got.Data)
	}
	if got := pig[EntityIndexAirSupply]; string(got.Data) != string(IntEntry(EntityIndexAirSupply, 300).Data) {
		t.Fatalf("pig air default = %x", got.Data)
	}
	if DefaultMetadata(-1) != nil || DefaultMetadata(1<<20) != nil {
		t.Fatal("unknown type ids must have no defaults")
	}
}

func TestNonDefaultAndChanged(t *testing.T) {
	pig := TypeID("minecraft:pig")
	md := Metadata{
		FloatEntry(LivingEntityIndexHealth, 10),
		IntEntry(EntityIndexAirSupply, 300),
		ByteEntry(0, 0),
		ByteEntry(MobIndexMobFlags, 0),
	}
	got := md.NonDefault(pig)
	if len(got) != 1 || got[0].Index != LivingEntityIndexHealth {
		t.Fatalf("NonDefault = %+v", got)
	}
	next := Metadata{FloatEntry(LivingEntityIndexHealth, 10), ByteEntry(0, 0x20), IntEntry(EntityIndexAirSupply, 299)}
	changed := next.Changed(md)
	if len(changed) != 2 || changed[0].Index != 0 || changed[1].Index != EntityIndexAirSupply {
		t.Fatalf("Changed = %+v", changed)
	}
}
