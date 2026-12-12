package packets_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-mclib/data/packets"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func TestLoginWireBoundaries(t *testing.T) {
	key := []byte{0x30, 0x2a, 0x30, 5, 6, 3, 0x2b, 0x65, 0x6e, 3, 0x21, 0}
	key = append(key, bytes.Repeat([]byte{9}, 32)...)
	signature := [32]byte{0xff, 1, 31: 0xee}
	success := append(make([]byte, 16), 1, 'A', 0)
	success = append(success, make([]byte, 16)...)
	for _, tc := range []struct {
		packet packetCodec
		wire   []byte
	}{
		{&packets.S2CKey{Salt: -2, ServerID: "s", ServerKey: key, ShouldAuthenticate: true}, append(append([]byte{255, 255, 255, 255, 255, 255, 255, 254, 1, 's', 44}, key...), 1)},
		{&packets.C2SKey{ClientKey: key, Signature: signature}, append(append([]byte{44}, key...), signature[:]...)},
		{&packets.S2CLoginFinished{Profile: packets.GameProfile{Name: "A"}, Options: 3}, append(success, 3)},
		{&packets.S2CApplyOptions{Options: 0x81}, []byte{0x81}},
		{&packets.S2CSetupCompression{Threshold: 256}, []byte{0x80, 2}},
		{&packets.S2CCustomQuery{MessageID: 4, Channel: "x:y", Data: []byte{255}}, []byte{4, 3, 'x', ':', 'y', 255}},
		{&packets.C2SCustomQueryAnswer{MessageID: 4, Data: ns.Some([]byte{255})}, []byte{4, 1, 255}},
		{&packets.S2CTransferPlay{Host: "h", Port: 25565, Properties: map[ns.String]ns.String{"k": "v"}}, []byte{1, 'h', 221, 199, 1, 1, 1, 'k', 1, 'v'}},
		{&packets.S2CTransferConfiguration{Host: "h", Port: 1}, []byte{1, 'h', 1, 0}},
	} {
		out := ns.NewWriter()
		if err := tc.packet.Write(out); err != nil || !bytes.Equal(out.Bytes(), tc.wire) {
			t.Errorf("%T encoded %x, %v, want %x", tc.packet, out.Bytes(), err, tc.wire)
		}
		in := bytes.NewReader(tc.wire)
		if err := tc.packet.Read(ns.NewReaderFrom(in)); err != nil || in.Len() != 0 {
			t.Errorf("%T decoded with %d bytes left: %v", tc.packet, in.Len(), err)
		}
	}
	if err := new(packets.S2CLoginFinished).Read(ns.NewReader(success)); err == nil {
		t.Fatal("accepted login success without option flags")
	}
	if err := new(packets.C2SKey).Read(ns.NewReader(append(append([]byte{44}, key...), signature[:31]...))); err == nil {
		t.Fatal("accepted truncated signature")
	}
}

func TestHandshakeAddressLimit(t *testing.T) {
	for _, addr := range []string{strings.Repeat("a", 1024), strings.Repeat("a", 1025), strings.Repeat("\U00010000", 513)} {
		p := packets.C2SIntention{ServerAddress: ns.String(addr), Intent: 2}
		w := ns.NewWriter()
		err := p.Write(w)
		if len(addr) == 1024 {
			var decoded packets.C2SIntention
			if err != nil || decoded.Read(ns.NewReader(w.Bytes())) != nil || decoded != p {
				t.Fatalf("maximum-size address did not round-trip: %v", err)
			}
		} else if err == nil {
			t.Fatalf("accepted overlong address (%d bytes)", len(addr))
		}
	}
}
