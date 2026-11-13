package packets_test

import (
	"bytes"
	"testing"

	"github.com/go-mclib/data/packets"
	"github.com/go-mclib/nbt"
	jp "github.com/go-mclib/protocol/javaproto"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func TestWaypointWire(t *testing.T) {
	id := ns.UUID{0: 1, 15: 2}
	in := &packets.S2CWaypoint{
		Operation: packets.WaypointTrack, IsUUID: true, UUID: id, Style: "minecraft:default",
		HasColor: true, Color: 0x123456, Type: packets.WaypointVec3i, X: 1, Y: -2, Z: 3,
	}
	wire, err := jp.ToWire(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0, 1}
	want = append(want, id[:]...)
	want = append(want, 17)
	want = append(want, "minecraft:default"...)
	want = append(want, 1, 0x12, 0x34, 0x56, 1, 1, 0xfe, 0xff, 0xff, 0xff, 0x0f, 3)
	if !bytes.Equal(wire.Data, want) {
		t.Fatalf("wire = %x, want %x", wire.Data, want)
	}
	roundTrip(t, in, &packets.S2CWaypoint{})
	roundTrip(t, &packets.S2CWaypoint{Operation: packets.WaypointUpdate, IsUUID: true, Style: "minecraft:bowtie",
		Type: packets.WaypointAzimuth, Angle: 1.5}, &packets.S2CWaypoint{})
	roundTrip(t, &packets.S2CWaypoint{Operation: packets.WaypointUntrack, Name: "x", Style: "minecraft:default",
		Type: packets.WaypointChunk, X: -4, Z: 9}, &packets.S2CWaypoint{})
}

func TestShowDialogHolderWire(t *testing.T) {
	roundTrip(t, &packets.S2CShowDialogPlay{DialogID: 3}, &packets.S2CShowDialogPlay{})
	inline := &packets.S2CShowDialogPlay{Dialog: nbt.Compound{"type": nbt.String("minecraft:notice")}}
	roundTrip(t, inline, &packets.S2CShowDialogPlay{})
	wire, err := jp.ToWire(inline)
	if err != nil {
		t.Fatal(err)
	}
	if wire.Data[0] != 0 {
		t.Fatalf("inline holder id = %d, want 0", wire.Data[0])
	}
}
