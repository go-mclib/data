package packets_test

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/go-mclib/data/packets"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func TestLoginOptionalPreviousGameMode(t *testing.T) {
	// Previous survival is encoded as 1. The flat flag follows immediately.
	wire, err := hex.DecodeString("000000070001136d696e6563726166743a6f766572776f726c64140a0800010000136d696e6563726166743a6f766572776f726c6403010100053f0100")
	if err != nil {
		t.Fatal(err)
	}
	var packet packets.S2CLogin
	reader := bytes.NewReader(append(append([]byte(nil), wire...), 0x5a))
	if err := packet.Read(ns.NewReaderFrom(reader)); err != nil {
		t.Fatal(err)
	}
	if packet.EntityID != 7 || packet.GameMode != 3 || packet.PreviousGameMode != 0 || !bool(packet.IsFlat) || packet.DeathLocation.Present || packet.PortalCooldown != 5 || packet.SeaLevel != 63 || !bool(packet.OnlineMode) || bool(packet.EnforcesSecureChat) {
		t.Fatalf("login spawn info = %+v", packet)
	}
	if sentinel, err := reader.ReadByte(); err != nil || sentinel != 0x5a || reader.Len() != 0 {
		t.Fatalf("login payload boundary: sentinel=%x, err=%v", sentinel, err)
	}
	out := ns.NewWriter()
	if err := packet.Write(out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), wire) {
		t.Fatalf("login wire = %x; want %x", out.Bytes(), wire)
	}
}

func TestPlayerActionAndAnimateOrdinals(t *testing.T) {
	for _, tc := range []struct {
		action ns.VarInt
		wire   byte
	}{
		{packets.PlayerActionStartDestroyBlock, 0},
		{packets.PlayerActionChangeDestroyDirection, 1},
		{packets.PlayerActionAbortDestroyBlock, 2},
		{packets.PlayerActionStopDestroyBlock, 3},
		{packets.PlayerActionDropAllItems, 4},
		{packets.PlayerActionDropItem, 5},
		{packets.PlayerActionReleaseUseItem, 6},
		{packets.PlayerActionCancelUseItem, 7},
		{packets.PlayerActionSwapItemWithOffhand, 8},
		{packets.PlayerActionStab, 9},
	} {
		p := packets.C2SPlayerAction{Status: tc.action, Face: 2, Sequence: 1}
		out := ns.NewWriter()
		if err := p.Write(out); err != nil {
			t.Fatal(err)
		}
		want := []byte{tc.wire, 0, 0, 0, 0, 0, 0, 0, 0, 2, 1}
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("action %d wire = %x; want %x", tc.action, out.Bytes(), want)
		}
	}
	for _, tc := range []struct {
		animation ns.Uint8
		wire      byte
	}{
		{packets.AnimateWakeUp, 0},
		{packets.AnimateCriticalHit, 1},
		{packets.AnimateMagicCriticalHit, 2},
	} {
		p := packets.S2CAnimate{EntityID: 1, Animation: tc.animation}
		out := ns.NewWriter()
		if err := p.Write(out); err != nil {
			t.Fatal(err)
		}
		if want := []byte{1, tc.wire}; !bytes.Equal(out.Bytes(), want) {
			t.Fatalf("animation wire = %x; want %x", out.Bytes(), want)
		}
	}
}

func TestTransientBlockAndSignSlotFixtures(t *testing.T) {
	for _, tc := range []struct {
		packet packetCodec
		wire   []byte
	}{
		{&packets.S2CAddTransientBlock{BlockState: 300}, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0xac, 2}},
		{&packets.S2COpenSignEditor{Slot: packets.SignTextBack}, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{&packets.S2COpenSignEditor{Slot: packets.SignTextFront}, []byte{0, 0, 0, 0, 0, 0, 0, 0, 1}},
	} {
		out := ns.NewWriter()
		if err := tc.packet.Write(out); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), tc.wire) {
			t.Fatalf("%T wire = %x; want %x", tc.packet, out.Bytes(), tc.wire)
		}
	}
}

func TestExplosionOptionalEffectsAndWeightedParticleBoundary(t *testing.T) {
	// Center, radius and fixed-width block count are followed by two independent
	// optionals, then the weighted list (including unframed dust options).
	for _, tc := range []struct {
		name, effects string
		particle      bool
		sound         bool
	}{
		{"neither", "0000", false, false},
		{"particle", "011e00", true, false},
		{"sound", "0001bc05", false, true},
		{"both", "011e01bc05", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tail, err := hex.DecodeString("408000000000012c" + tc.effects + "0115001234563fc000003f8000003f00000002")
			if err != nil {
				t.Fatal(err)
			}
			wire := append(make([]byte, 24), tail...)
			r := bytes.NewReader(append(wire, 0x5a))
			var p packets.S2CExplode
			if err := p.Read(ns.NewReaderFrom(r)); err != nil {
				t.Fatal(err)
			}
			if p.Radius != 4 || p.BlockCount != 300 || p.ExplosionParticle.Present != tc.particle || p.ExplosionSound.Present != tc.sound ||
				tc.particle && p.ExplosionParticle.Value.ParticleID != 30 || tc.sound && p.ExplosionSound.Value.RegistryID != 699 || len(p.BlockParticles) != 1 {
				t.Fatalf("decoded explosion = %+v", p)
			}
			block := p.BlockParticles[0]
			if block.Particle.ParticleID != 21 || !bytes.Equal(block.Particle.Data, []byte{0, 0x12, 0x34, 0x56, 0x3f, 0xc0, 0, 0}) ||
				block.Scaling != 1 || block.Speed != 0.5 || block.Weight != 2 {
				t.Fatalf("block particle = %+v", block)
			}
			if next, err := r.ReadByte(); err != nil || next != 0x5a || r.Len() != 0 {
				t.Fatalf("explosion boundary: next=%x, remaining=%d, err=%v", next, r.Len(), err)
			}
			out := ns.NewWriter()
			if err := p.Write(out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), wire) {
				t.Fatalf("explosion wire = %x; want %x", out.Bytes(), wire)
			}
			if err := p.Read(ns.NewReader(wire[:len(wire)-1])); err == nil {
				t.Fatal("accepted explosion with missing particle weight")
			}
		})
	}
}
