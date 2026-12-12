//go:generate go run generate.go .

package packets

import (
	"errors"
	"fmt"
	"unicode/utf16"

	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// C2SIntention represents "Handshake".
//
// This packet causes the server to switch into the target state. It should be
// sent right after opening the TCP connection to prevent the server from disconnecting.
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Handshake
type C2SIntention struct {
	ProtocolVersion ns.VarInt
	// Hostname or IP, optionally followed by ?key=value&... connection properties.
	ServerAddress ns.String
	// Default is 25565.
	ServerPort ns.Uint16
	// 1 for Status, 2 for Login, 3 for Transfer.
	Intent ns.VarInt
}

func (p *C2SIntention) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ProtocolVersion, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ServerAddress, err = buf.ReadString(1024); err != nil {
		return err
	}
	if p.ServerPort, err = buf.ReadUint16(); err != nil {
		return err
	}
	if p.Intent, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.validate()
}

func (p *C2SIntention) validate() error {
	if p.Intent < 1 || p.Intent > 3 {
		return fmt.Errorf("unknown connection intent %d", p.Intent)
	}
	if len(p.ServerAddress) > 1024 {
		n := 0
		for _, r := range p.ServerAddress {
			n += utf16.RuneLen(r)
			if n > 1024 {
				return errors.New("server address exceeds 1024 UTF-16 code units")
			}
		}
	}
	return nil
}

func (p *C2SIntention) Write(buf *ns.PacketBuffer) error {
	if err := p.validate(); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ProtocolVersion); err != nil {
		return err
	}
	if err := buf.WriteString(p.ServerAddress); err != nil {
		return err
	}
	if err := buf.WriteUint16(p.ServerPort); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Intent)
}
