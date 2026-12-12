package packets

import (
	"errors"
	"fmt"

	"github.com/go-mclib/data/items"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// C2SAcceptTeleportation represents "Confirm Teleportation".
//
// Sent by client as confirmation of Synchronize Player Position.
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Confirm_Teleportation
type C2SAcceptTeleportation struct {
	TeleportID ns.VarInt
	X          ns.Float64
	Y          ns.Float64
	Z          ns.Float64
	Yaw        ns.Float32
	Pitch      ns.Float32
}

func (p *C2SAcceptTeleportation) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TeleportID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Y, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Z, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Pitch, err = buf.ReadFloat32()
	return err
}

func (p *C2SAcceptTeleportation) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TeleportID); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Y); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Z); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	return buf.WriteFloat32(p.Pitch)
}

// C2SBlockEntityTagQuery represents "Query Block Entity Tag".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Query_Block_Entity_Tag
type C2SBlockEntityTagQuery struct {
	TransactionID ns.VarInt
	Location      ns.Position
}

func (p *C2SBlockEntityTagQuery) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TransactionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Location, err = buf.ReadPosition()
	return err
}

func (p *C2SBlockEntityTagQuery) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TransactionID); err != nil {
		return err
	}
	return buf.WritePosition(p.Location)
}

// C2SBundleItemSelected represents "Bundle Item Selected".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Bundle_Item_Selected
type C2SBundleItemSelected struct {
	SlotOfBundle ns.VarInt
	SlotInBundle ns.VarInt
}

func (p *C2SBundleItemSelected) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.SlotOfBundle, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.SlotInBundle, err = buf.ReadVarInt()
	return err
}

func (p *C2SBundleItemSelected) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.SlotOfBundle); err != nil {
		return err
	}
	return buf.WriteVarInt(p.SlotInBundle)
}

// C2SChangeDifficulty represents "Change Difficulty".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Change_Difficulty
type C2SChangeDifficulty struct {
	NewDifficulty ns.Uint8
}

func (p *C2SChangeDifficulty) Read(buf *ns.PacketBuffer) error {
	var err error
	p.NewDifficulty, err = buf.ReadUint8()
	return err
}

func (p *C2SChangeDifficulty) Write(buf *ns.PacketBuffer) error {
	return buf.WriteUint8(p.NewDifficulty)
}

// C2SChangeGameMode represents "Change Game Mode".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Change_Game_Mode
type C2SChangeGameMode struct {
	GameMode ns.VarInt
}

func (p *C2SChangeGameMode) Read(buf *ns.PacketBuffer) error {
	var err error
	p.GameMode, err = buf.ReadVarInt()
	return err
}

func (p *C2SChangeGameMode) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.GameMode)
}

// C2SChatAck represents "Acknowledge Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Acknowledge_Message
type C2SChatAck struct {
	MessageCount ns.VarInt
}

func (p *C2SChatAck) Read(buf *ns.PacketBuffer) error {
	var err error
	p.MessageCount, err = buf.ReadVarInt()
	return err
}

func (p *C2SChatAck) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.MessageCount)
}

// C2SChatCommand represents "Chat Command".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chat_Command
type C2SChatCommand struct {
	Command ns.String
}

func (p *C2SChatCommand) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Command, err = buf.ReadString(32767)
	return err
}

func (p *C2SChatCommand) Write(buf *ns.PacketBuffer) error {
	return buf.WriteString(p.Command)
}

// C2SChatCommandSigned represents "Signed Chat Command".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Signed_Chat_Command
type CommandArgumentSignature struct {
	Name      ns.String
	Signature [256]byte
}

type C2SChatCommandSigned struct {
	Command            ns.String
	Timestamp          ns.Int64
	Salt               ns.Int64
	ArgumentSignatures []CommandArgumentSignature
	MessageCount       ns.VarInt
	Acknowledged       *ns.FixedBitSet
	Checksum           ns.Int8
}

func (p *C2SChatCommandSigned) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Command, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Timestamp, err = buf.ReadInt64(); err != nil {
		return err
	}
	if p.Salt, err = buf.ReadInt64(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 8 {
		return fmt.Errorf("invalid command signature count: %d", count)
	}
	p.ArgumentSignatures = make([]CommandArgumentSignature, int(count))
	for i := range p.ArgumentSignatures {
		if p.ArgumentSignatures[i].Name, err = buf.ReadString(16); err != nil {
			return err
		}
		if _, err = buf.Read(p.ArgumentSignatures[i].Signature[:]); err != nil {
			return err
		}
	}
	if p.MessageCount, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Acknowledged, err = buf.ReadFixedBitSet(20); err != nil {
		return err
	}
	p.Checksum, err = buf.ReadInt8()
	return err
}

func (p *C2SChatCommandSigned) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.Command); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Timestamp); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Salt); err != nil {
		return err
	}
	if len(p.ArgumentSignatures) > 8 {
		return fmt.Errorf("too many command signatures")
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.ArgumentSignatures))); err != nil {
		return err
	}
	for _, argument := range p.ArgumentSignatures {
		if len(argument.Name) == 0 || len(argument.Name) > 16 {
			return fmt.Errorf("invalid signed argument name")
		}
		if err := buf.WriteString(argument.Name); err != nil {
			return err
		}
		if _, err := buf.Write(argument.Signature[:]); err != nil {
			return err
		}
	}
	if err := buf.WriteVarInt(p.MessageCount); err != nil {
		return err
	}
	if err := writeAcknowledged(buf, p.Acknowledged); err != nil {
		return err
	}
	return buf.WriteInt8(p.Checksum)
}

// C2SChat represents "Chat Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chat_Message
type C2SChat struct {
	Message      ns.String
	Timestamp    ns.Int64
	Salt         ns.Int64
	Signature    ns.PrefixedOptional[ns.ByteArray]
	MessageCount ns.VarInt
	Acknowledged *ns.FixedBitSet
	Checksum     ns.Int8
}

func (p *C2SChat) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Message, err = buf.ReadString(256); err != nil {
		return err
	}
	if p.Timestamp, err = buf.ReadInt64(); err != nil {
		return err
	}
	if p.Salt, err = buf.ReadInt64(); err != nil {
		return err
	}
	if err = p.Signature.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.ByteArray, error) {
		return b.ReadFixedByteArray(256)
	}); err != nil {
		return err
	}
	if p.MessageCount, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Acknowledged, err = buf.ReadFixedBitSet(20); err != nil {
		return err
	}
	p.Checksum, err = buf.ReadInt8()
	return err
}

func (p *C2SChat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.Message); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Timestamp); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Salt); err != nil {
		return err
	}
	if err := p.Signature.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.ByteArray) error {
		return b.WriteFixedByteArray(v)
	}); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.MessageCount); err != nil {
		return err
	}
	if err := writeAcknowledged(buf, p.Acknowledged); err != nil {
		return err
	}
	return buf.WriteInt8(p.Checksum)
}

// C2SChatSessionUpdate represents "Player Session".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Session
type C2SChatSessionUpdate struct {
	SessionID    ns.UUID
	ExpiresAt    ns.Int64
	PublicKey    ns.ByteArray
	KeySignature ns.ByteArray
}

func (p *C2SChatSessionUpdate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.SessionID, err = buf.ReadUUID(); err != nil {
		return err
	}
	if p.ExpiresAt, err = buf.ReadInt64(); err != nil {
		return err
	}
	if p.PublicKey, err = buf.ReadByteArray(512); err != nil {
		return err
	}
	p.KeySignature, err = buf.ReadByteArray(4096)
	return err
}

func (p *C2SChatSessionUpdate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUUID(p.SessionID); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.ExpiresAt); err != nil {
		return err
	}
	if err := buf.WriteByteArray(p.PublicKey); err != nil {
		return err
	}
	return buf.WriteByteArray(p.KeySignature)
}

// C2SChunkBatchReceived represents "Chunk Batch Received".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chunk_Batch_Received
type C2SChunkBatchReceived struct {
	ChunksPerTick ns.Float32
}

func (p *C2SChunkBatchReceived) Read(buf *ns.PacketBuffer) error {
	var err error
	p.ChunksPerTick, err = buf.ReadFloat32()
	return err
}

func (p *C2SChunkBatchReceived) Write(buf *ns.PacketBuffer) error {
	return buf.WriteFloat32(p.ChunksPerTick)
}

// C2SClientCommand represents "Client Status".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Client_Status
type C2SClientCommand struct {
	ActionID ns.VarInt
}

func (p *C2SClientCommand) Read(buf *ns.PacketBuffer) error {
	var err error
	p.ActionID, err = buf.ReadVarInt()
	return err
}

func (p *C2SClientCommand) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.ActionID)
}

// C2SClientTickEnd represents "Client Tick End".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Client_Tick_End
type C2SClientTickEnd struct{}

func (p *C2SClientTickEnd) Read(*ns.PacketBuffer) error  { return nil }
func (p *C2SClientTickEnd) Write(*ns.PacketBuffer) error { return nil }

// C2SClientInformationPlay represents "Client Information (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Client_Information_(Play)
type C2SClientInformationPlay struct {
	Locale              ns.String
	ViewDistance        ns.Int8
	ChatMode            ns.VarInt
	ChatColors          ns.Boolean
	DisplayedSkinParts  ns.Uint8
	MainHand            ns.VarInt
	EnableTextFiltering ns.Boolean
	AllowServerListings ns.Boolean
	ParticleStatus      ns.VarInt
}

func (p *C2SClientInformationPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Locale, err = buf.ReadString(16); err != nil {
		return err
	}
	if p.ViewDistance, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.ChatMode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ChatColors, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.DisplayedSkinParts, err = buf.ReadUint8(); err != nil {
		return err
	}
	if p.MainHand, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.EnableTextFiltering, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.AllowServerListings, err = buf.ReadBool(); err != nil {
		return err
	}
	p.ParticleStatus, err = buf.ReadVarInt()
	return err
}

func (p *C2SClientInformationPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.Locale); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.ViewDistance); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ChatMode); err != nil {
		return err
	}
	if err := buf.WriteBool(p.ChatColors); err != nil {
		return err
	}
	if err := buf.WriteUint8(p.DisplayedSkinParts); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.MainHand); err != nil {
		return err
	}
	if err := buf.WriteBool(p.EnableTextFiltering); err != nil {
		return err
	}
	if err := buf.WriteBool(p.AllowServerListings); err != nil {
		return err
	}
	return buf.WriteVarInt(p.ParticleStatus)
}

// C2SCommandSuggestion represents "Command Suggestions Request".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Command_Suggestions_Request
type C2SCommandSuggestion struct {
	TransactionID ns.VarInt
	Text          ns.String
}

func (p *C2SCommandSuggestion) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TransactionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Text, err = buf.ReadString(32500)
	return err
}

func (p *C2SCommandSuggestion) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TransactionID); err != nil {
		return err
	}
	return buf.WriteString(p.Text)
}

// C2SConfigurationAcknowledged represents "Acknowledge Configuration".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Acknowledge_Configuration
type C2SConfigurationAcknowledged struct{}

func (p *C2SConfigurationAcknowledged) Read(*ns.PacketBuffer) error  { return nil }
func (p *C2SConfigurationAcknowledged) Write(*ns.PacketBuffer) error { return nil }

// C2SContainerButtonClick represents "Click Container Button".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Click_Container_Button
type C2SContainerButtonClick struct {
	WindowID ns.VarInt
	ButtonID ns.VarInt
}

func (p *C2SContainerButtonClick) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.ButtonID, err = buf.ReadVarInt()
	return err
}

func (p *C2SContainerButtonClick) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.ButtonID)
}

// C2SContainerClick represents "Click Container".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Click_Container
type C2SContainerClick struct {
	WindowID     ns.VarInt
	StateID      ns.VarInt
	Slot         ns.Int16
	Button       ns.Int8
	Mode         ns.VarInt
	ChangedSlots []ChangedSlot
	CarriedItem  ns.HashedSlot
}

// ChangedSlot represents a slot that was modified by a container click.
type ChangedSlot struct {
	SlotNum ns.Int16
	Item    ns.HashedSlot
}

func (p *C2SContainerClick) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.StateID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Slot, err = buf.ReadInt16(); err != nil {
		return err
	}
	if p.Button, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Mode, err = buf.ReadVarInt(); err != nil {
		return err
	}

	// changed slots: VarInt count, then (Int16 slotNum + HashedSlot) pairs
	count, err := readCount(buf, "changed slot", 128)
	if err != nil {
		return err
	}
	p.ChangedSlots = make([]ChangedSlot, count)
	for i := range p.ChangedSlots {
		if p.ChangedSlots[i].SlotNum, err = buf.ReadInt16(); err != nil {
			return err
		}
		if p.ChangedSlots[i].Item, err = buf.ReadHashedSlot(); err != nil {
			return err
		}
	}

	p.CarriedItem, err = buf.ReadHashedSlot()
	return err
}

func (p *C2SContainerClick) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.StateID); err != nil {
		return err
	}
	if err := buf.WriteInt16(p.Slot); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Button); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Mode); err != nil {
		return err
	}

	if err := buf.WriteVarInt(ns.VarInt(len(p.ChangedSlots))); err != nil {
		return err
	}
	for _, cs := range p.ChangedSlots {
		if err := buf.WriteInt16(cs.SlotNum); err != nil {
			return err
		}
		if err := buf.WriteHashedSlot(cs.Item); err != nil {
			return err
		}
	}

	return buf.WriteHashedSlot(p.CarriedItem)
}

// C2SContainerClose represents "Close Container".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Close_Container
type C2SContainerClose struct {
	WindowID ns.VarInt
}

func (p *C2SContainerClose) Read(buf *ns.PacketBuffer) error {
	var err error
	p.WindowID, err = buf.ReadVarInt()
	return err
}

func (p *C2SContainerClose) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.WindowID)
}

// C2SContainerSlotStateChanged represents "Change Container Slot State".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Change_Container_Slot_State
type C2SContainerSlotStateChanged struct {
	SlotID      ns.VarInt
	WindowID    ns.VarInt
	SlotEnabled ns.Boolean
}

func (p *C2SContainerSlotStateChanged) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.SlotID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.SlotEnabled, err = buf.ReadBool()
	return err
}

func (p *C2SContainerSlotStateChanged) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.SlotID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	return buf.WriteBool(p.SlotEnabled)
}

// C2SCookieResponsePlay represents "Cookie Response (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Cookie_Response_(Play)
type C2SCookieResponsePlay struct {
	Key     ns.Identifier
	Payload ns.PrefixedOptional[ns.ByteArray]
}

func (p *C2SCookieResponsePlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Key, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	return p.Payload.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.ByteArray, error) {
		return b.ReadByteArray(5120)
	})
}

func (p *C2SCookieResponsePlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.Key); err != nil {
		return err
	}
	return p.Payload.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.ByteArray) error {
		return b.WriteByteArray(v)
	})
}

// C2SCustomPayloadPlay represents "Serverbound Plugin Message (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Serverbound_Plugin_Message_(Play)
type C2SCustomPayloadPlay struct {
	Channel ns.Identifier
	Data    ns.ByteArray
}

func (p *C2SCustomPayloadPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Channel, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *C2SCustomPayloadPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.Channel); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

// C2SDebugSubscriptionRequest represents "Debug Subscription Request".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Subscription_Request
type C2SDebugSubscriptionRequest struct {
	Subscriptions []ns.VarInt
}

func (p *C2SDebugSubscriptionRequest) Read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "debug subscription", 32)
	if err != nil {
		return err
	}
	p.Subscriptions = make([]ns.VarInt, count)
	for i := range p.Subscriptions {
		if p.Subscriptions[i], err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (p *C2SDebugSubscriptionRequest) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Subscriptions))); err != nil {
		return err
	}
	for _, sub := range p.Subscriptions {
		if err := buf.WriteVarInt(sub); err != nil {
			return err
		}
	}
	return nil
}

// C2SEditBook represents "Edit Book".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Edit_Book
type C2SEditBook struct {
	Slot    ns.VarInt
	Entries []ns.String
	Title   ns.PrefixedOptional[ns.String]
}

func (p *C2SEditBook) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Slot, err = buf.ReadVarInt(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 100 {
		return fmt.Errorf("book page count %d exceeds maximum 100", count)
	}
	p.Entries = make([]ns.String, int(count))
	for i := range p.Entries {
		if p.Entries[i], err = buf.ReadString(1024); err != nil {
			return err
		}
	}
	return p.Title.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.String, error) {
		return b.ReadString(32)
	})
}

func (p *C2SEditBook) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Slot); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Entries))); err != nil {
		return err
	}
	for _, entry := range p.Entries {
		if err := buf.WriteString(entry); err != nil {
			return err
		}
	}
	return p.Title.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.String) error {
		return b.WriteString(v)
	})
}

// C2SEntityTagQuery represents "Query Entity Tag".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Query_Entity_Tag
type C2SEntityTagQuery struct {
	TransactionID ns.VarInt
	EntityID      ns.VarInt
}

func (p *C2SEntityTagQuery) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TransactionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.EntityID, err = buf.ReadVarInt()
	return err
}

func (p *C2SEntityTagQuery) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TransactionID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.EntityID)
}

// C2SInteract represents "Interact".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Interact
// C2SInteract represents "Interact".
// In 26.1, this was simplified to a flat record. Attack is now a separate packet (C2SAttack).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Interact
type C2SInteract struct {
	EntityID             ns.VarInt
	Hand                 ns.VarInt
	Location             ns.LpVec3
	UsingSecondaryAction ns.Boolean
}

func (p *C2SInteract) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Hand, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadLpVec3(); err != nil {
		return err
	}
	p.UsingSecondaryAction, err = buf.ReadBool()
	return err
}

func (p *C2SInteract) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Hand); err != nil {
		return err
	}
	if err := buf.WriteLpVec3(p.Location); err != nil {
		return err
	}
	return buf.WriteBool(p.UsingSecondaryAction)
}

// C2SAttack represents "Attack" (new in 26.1, split from Interact).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Attack
type C2SAttack struct {
	EntityID ns.VarInt
}

func (p *C2SAttack) Read(buf *ns.PacketBuffer) error {
	var err error
	p.EntityID, err = buf.ReadVarInt()
	return err
}

func (p *C2SAttack) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.EntityID)
}

// C2SJigsawGenerate represents "Jigsaw Generate".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Jigsaw_Generate
type C2SJigsawGenerate struct {
	Location    ns.Position
	Levels      ns.VarInt
	KeepJigsaws ns.Boolean
}

func (p *C2SJigsawGenerate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Levels, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.KeepJigsaws, err = buf.ReadBool()
	return err
}

func (p *C2SJigsawGenerate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Levels); err != nil {
		return err
	}
	return buf.WriteBool(p.KeepJigsaws)
}

// C2SKeepAlivePlay represents "Serverbound Keep Alive (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Serverbound_Keep_Alive_(Play)
type C2SKeepAlivePlay struct {
	KeepAliveID ns.Int64
}

func (p *C2SKeepAlivePlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.KeepAliveID, err = buf.ReadInt64()
	return err
}

func (p *C2SKeepAlivePlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt64(p.KeepAliveID)
}

// C2SLockDifficulty represents "Lock Difficulty".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Lock_Difficulty
type C2SLockDifficulty struct {
	Locked ns.Boolean
}

func (p *C2SLockDifficulty) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Locked, err = buf.ReadBool()
	return err
}

func (p *C2SLockDifficulty) Write(buf *ns.PacketBuffer) error {
	return buf.WriteBool(p.Locked)
}

// C2SMovePlayerPos represents "Set Player Position".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Player_Position
type C2SMovePlayerPos struct {
	X     ns.Float64
	FeetY ns.Float64
	Z     ns.Float64
	Flags ns.Int8
}

func (p *C2SMovePlayerPos) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.FeetY, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Z, err = buf.ReadFloat64(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SMovePlayerPos) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.FeetY); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Z); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// C2SMovePlayerPosRot represents "Set Player Position and Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Player_Position_And_Rotation
type C2SMovePlayerPosRot struct {
	X     ns.Float64
	FeetY ns.Float64
	Z     ns.Float64
	Yaw   ns.Float32
	Pitch ns.Float32
	Flags ns.Int8
}

func (p *C2SMovePlayerPosRot) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.FeetY, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Z, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SMovePlayerPosRot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.FeetY); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Z); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// C2SMovePlayerRot represents "Set Player Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Player_Rotation
type C2SMovePlayerRot struct {
	Yaw   ns.Float32
	Pitch ns.Float32
	Flags ns.Int8
}

func (p *C2SMovePlayerRot) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SMovePlayerRot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// C2SMovePlayerStatusOnly represents "Set Player Movement Flags".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Player_Movement_Flags
type C2SMovePlayerStatusOnly struct {
	Flags ns.Int8
}

func (p *C2SMovePlayerStatusOnly) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SMovePlayerStatusOnly) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt8(p.Flags)
}

// C2SMoveVehicle represents "Move Vehicle (serverbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Move_Vehicle_(Serverbound)
type C2SMoveVehicle struct {
	X        ns.Float64
	Y        ns.Float64
	Z        ns.Float64
	Yaw      ns.Float32
	Pitch    ns.Float32
	OnGround ns.Boolean
}

func (p *C2SMoveVehicle) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Y, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Z, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.OnGround, err = buf.ReadBool()
	return err
}

func (p *C2SMoveVehicle) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Y); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Z); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteBool(p.OnGround)
}

// C2SPaddleBoat represents "Paddle Boat".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Paddle_Boat
type C2SPaddleBoat struct {
	LeftPaddleTurning  ns.Boolean
	RightPaddleTurning ns.Boolean
}

func (p *C2SPaddleBoat) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.LeftPaddleTurning, err = buf.ReadBool(); err != nil {
		return err
	}
	p.RightPaddleTurning, err = buf.ReadBool()
	return err
}

func (p *C2SPaddleBoat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteBool(p.LeftPaddleTurning); err != nil {
		return err
	}
	return buf.WriteBool(p.RightPaddleTurning)
}

// C2SPickItemFromBlock represents "Pick Item From Block".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Pick_Item_From_Block
type C2SPickItemFromBlock struct {
	Location    ns.Position
	IncludeData ns.Boolean
}

func (p *C2SPickItemFromBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.IncludeData, err = buf.ReadBool()
	return err
}

func (p *C2SPickItemFromBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteBool(p.IncludeData)
}

// C2SPickItemFromEntity represents "Pick Item From Entity".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Pick_Item_From_Entity
type C2SPickItemFromEntity struct {
	EntityID    ns.VarInt
	IncludeData ns.Boolean
}

func (p *C2SPickItemFromEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.IncludeData, err = buf.ReadBool()
	return err
}

func (p *C2SPickItemFromEntity) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteBool(p.IncludeData)
}

// C2SPingRequestPlay represents "Ping Request (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Ping_Request_(Play)
type C2SPingRequestPlay struct {
	Payload ns.Int64
}

func (p *C2SPingRequestPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Payload, err = buf.ReadInt64()
	return err
}

func (p *C2SPingRequestPlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt64(p.Payload)
}

// C2SPlaceRecipe represents "Place Recipe".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Place_Recipe
type C2SPlaceRecipe struct {
	WindowID ns.VarInt
	RecipeID ns.VarInt
	MakeAll  ns.Boolean
}

func (p *C2SPlaceRecipe) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.RecipeID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.MakeAll, err = buf.ReadBool()
	return err
}

func (p *C2SPlaceRecipe) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.RecipeID); err != nil {
		return err
	}
	return buf.WriteBool(p.MakeAll)
}

// C2SPlayerAbilities represents "Player Abilities (serverbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Abilities_(Serverbound)
type C2SPlayerAbilities struct {
	Flags ns.Int8
}

func (p *C2SPlayerAbilities) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SPlayerAbilities) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt8(p.Flags)
}

// Player action ordinals in ServerboundPlayerActionPacket.Action.
const (
	PlayerActionStartDestroyBlock ns.VarInt = iota
	PlayerActionChangeDestroyDirection
	PlayerActionAbortDestroyBlock
	PlayerActionStopDestroyBlock
	PlayerActionDropAllItems
	PlayerActionDropItem
	PlayerActionReleaseUseItem
	PlayerActionCancelUseItem
	PlayerActionSwapItemWithOffhand
	PlayerActionStab
)

// C2SPlayerAction represents "Player Action".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Action
type C2SPlayerAction struct {
	Status   ns.VarInt
	Location ns.Position
	Face     ns.Int8
	Sequence ns.VarInt
}

func (p *C2SPlayerAction) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Status, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Face, err = buf.ReadInt8(); err != nil {
		return err
	}
	p.Sequence, err = buf.ReadVarInt()
	return err
}

func (p *C2SPlayerAction) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Status); err != nil {
		return err
	}
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Face); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Sequence)
}

// C2SPlayerCommand represents "Player Command".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Command
type C2SPlayerCommand struct {
	EntityID  ns.VarInt
	ActionID  ns.VarInt
	JumpBoost ns.VarInt
}

func (p *C2SPlayerCommand) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ActionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.JumpBoost, err = buf.ReadVarInt()
	return err
}

func (p *C2SPlayerCommand) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ActionID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.JumpBoost)
}

// C2SPlayerInput represents "Player Input".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Input
type C2SPlayerInput struct {
	Flags ns.Uint8
}

func (p *C2SPlayerInput) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Flags, err = buf.ReadUint8()
	return err
}

func (p *C2SPlayerInput) Write(buf *ns.PacketBuffer) error {
	return buf.WriteUint8(p.Flags)
}

// C2SPlayerLoaded represents "Player Loaded".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Loaded
type C2SPlayerLoaded struct{}

func (p *C2SPlayerLoaded) Read(*ns.PacketBuffer) error  { return nil }
func (p *C2SPlayerLoaded) Write(*ns.PacketBuffer) error { return nil }

// C2SPongPlay represents "Pong (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Pong_(Play)
type C2SPongPlay struct {
	PingID ns.Int32
}

func (p *C2SPongPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.PingID, err = buf.ReadInt32()
	return err
}

func (p *C2SPongPlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt32(p.PingID)
}

// C2SRecipeBookChangeSettings represents "Change Recipe Book Settings".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Change_Recipe_Book_Settings
type C2SRecipeBookChangeSettings struct {
	BookID       ns.VarInt
	BookOpen     ns.Boolean
	FilterActive ns.Boolean
}

func (p *C2SRecipeBookChangeSettings) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.BookID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.BookOpen, err = buf.ReadBool(); err != nil {
		return err
	}
	p.FilterActive, err = buf.ReadBool()
	return err
}

func (p *C2SRecipeBookChangeSettings) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.BookID); err != nil {
		return err
	}
	if err := buf.WriteBool(p.BookOpen); err != nil {
		return err
	}
	return buf.WriteBool(p.FilterActive)
}

// C2SRecipeBookSeenRecipe represents "Set Seen Recipe".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Seen_Recipe
type C2SRecipeBookSeenRecipe struct {
	RecipeID ns.VarInt
}

func (p *C2SRecipeBookSeenRecipe) Read(buf *ns.PacketBuffer) error {
	var err error
	p.RecipeID, err = buf.ReadVarInt()
	return err
}

func (p *C2SRecipeBookSeenRecipe) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.RecipeID)
}

// C2SRenameItem represents "Rename Item".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Rename_Item
type C2SRenameItem struct {
	ItemName ns.String
}

func (p *C2SRenameItem) Read(buf *ns.PacketBuffer) error {
	var err error
	p.ItemName, err = buf.ReadString(50)
	return err
}

func (p *C2SRenameItem) Write(buf *ns.PacketBuffer) error {
	return buf.WriteString(p.ItemName)
}

// C2SResourcePackPlay represents "Resource Pack Response (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Resource_Pack_Response_(Play)
type C2SResourcePackPlay struct {
	UUID   ns.UUID
	Result ns.VarInt
}

func (p *C2SResourcePackPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.UUID, err = buf.ReadUUID(); err != nil {
		return err
	}
	p.Result, err = buf.ReadVarInt()
	return err
}

func (p *C2SResourcePackPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUUID(p.UUID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Result)
}

// C2SSeenAdvancements represents "Seen Advancements".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Seen_Advancements
type C2SSeenAdvancements struct {
	Action ns.VarInt
	TabID  ns.Identifier // only present if Action is 0
}

func (p *C2SSeenAdvancements) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Action, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Action == 0 {
		p.TabID, err = buf.ReadIdentifier()
	}
	return err
}

func (p *C2SSeenAdvancements) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Action); err != nil {
		return err
	}
	if p.Action == 0 {
		return buf.WriteIdentifier(p.TabID)
	}
	return nil
}

// C2SSelectTrade represents "Select Trade".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Select_Trade
type C2SSelectTrade struct {
	SelectedSlot ns.VarInt
}

func (p *C2SSelectTrade) Read(buf *ns.PacketBuffer) error {
	var err error
	p.SelectedSlot, err = buf.ReadVarInt()
	return err
}

func (p *C2SSelectTrade) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.SelectedSlot)
}

// C2SSetBeacon represents "Set Beacon Effect".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Beacon_Effect
type C2SSetBeacon struct {
	PrimaryEffect   ns.PrefixedOptional[ns.VarInt]
	SecondaryEffect ns.PrefixedOptional[ns.VarInt]
}

func (p *C2SSetBeacon) Read(buf *ns.PacketBuffer) error {
	if err := p.PrimaryEffect.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.VarInt, error) {
		return b.ReadVarInt()
	}); err != nil {
		return err
	}
	return p.SecondaryEffect.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.VarInt, error) {
		return b.ReadVarInt()
	})
}

func (p *C2SSetBeacon) Write(buf *ns.PacketBuffer) error {
	if err := p.PrimaryEffect.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.VarInt) error {
		return b.WriteVarInt(v)
	}); err != nil {
		return err
	}
	return p.SecondaryEffect.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.VarInt) error {
		return b.WriteVarInt(v)
	})
}

// C2SSetCarriedItem represents "Set Held Item (serverbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Held_Item_(serverbound)
type C2SSetCarriedItem struct {
	Slot ns.Int16
}

func (p *C2SSetCarriedItem) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Slot, err = buf.ReadInt16()
	return err
}

func (p *C2SSetCarriedItem) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt16(p.Slot)
}

// C2SSetCommandBlock represents "Program Command Block".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Program_Command_Block
type C2SSetCommandBlock struct {
	Location ns.Position
	Command  ns.String
	Mode     ns.VarInt
	Flags    ns.Int8
}

func (p *C2SSetCommandBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Command, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Mode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SSetCommandBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteString(p.Command); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Mode); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// C2SSetCommandMinecart represents "Program Command Block Minecart".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Program_Command_Block_Minecart
type C2SSetCommandMinecart struct {
	EntityID    ns.VarInt
	Command     ns.String
	TrackOutput ns.Boolean
}

func (p *C2SSetCommandMinecart) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Command, err = buf.ReadString(32767); err != nil {
		return err
	}
	p.TrackOutput, err = buf.ReadBool()
	return err
}

func (p *C2SSetCommandMinecart) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteString(p.Command); err != nil {
		return err
	}
	return buf.WriteBool(p.TrackOutput)
}

// C2SSetCreativeModeSlot represents "Set Creative Mode Slot".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Creative_Mode_Slot
type C2SSetCreativeModeSlot struct {
	Slot        ns.Int16
	ClickedItem ns.Slot
}

func (p *C2SSetCreativeModeSlot) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Slot, err = buf.ReadInt16(); err != nil {
		return err
	}
	// uses length-prefixed format (OPTIONAL_UNTRUSTED_STREAM_CODEC in JE source code)
	p.ClickedItem, err = buf.ReadSlot(items.DecoderDelimited())
	return err
}

func (p *C2SSetCreativeModeSlot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt16(p.Slot); err != nil {
		return err
	}
	// uses length-prefixed format (OPTIONAL_UNTRUSTED_STREAM_CODEC in JE source code)
	return items.WriteRawSlotDelimited(buf, p.ClickedItem)
}

// C2SSetJigsawBlock represents "Program Jigsaw Block".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Program_Jigsaw_Block
type C2SSetJigsawBlock struct {
	Location          ns.Position
	Name              ns.Identifier
	Target            ns.Identifier
	Pool              ns.Identifier
	FinalState        ns.String
	JointType         ns.String
	SelectionPriority ns.VarInt
	PlacementPriority ns.VarInt
}

func (p *C2SSetJigsawBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Name, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.Target, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.Pool, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.FinalState, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.JointType, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.SelectionPriority, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.PlacementPriority, err = buf.ReadVarInt()
	return err
}

func (p *C2SSetJigsawBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.Name); err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.Target); err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.Pool); err != nil {
		return err
	}
	if err := buf.WriteString(p.FinalState); err != nil {
		return err
	}
	if err := buf.WriteString(p.JointType); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SelectionPriority); err != nil {
		return err
	}
	return buf.WriteVarInt(p.PlacementPriority)
}

// C2SSetStructureBlock represents "Program Structure Block".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Program_Structure_Block
type C2SSetStructureBlock struct {
	Location  ns.Position
	Action    ns.VarInt
	Mode      ns.VarInt
	Name      ns.String
	OffsetX   ns.Int8
	OffsetY   ns.Int8
	OffsetZ   ns.Int8
	SizeX     ns.Int8
	SizeY     ns.Int8
	SizeZ     ns.Int8
	Mirror    ns.VarInt
	Rotation  ns.VarInt
	Metadata  ns.String
	Integrity ns.Float32
	Seed      ns.VarLong
	Flags     ns.Int8
}

func (p *C2SSetStructureBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Action, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Mode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Name, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.OffsetX, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.OffsetY, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.OffsetZ, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.SizeX, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.SizeY, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.SizeZ, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Mirror, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Rotation, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Metadata, err = buf.ReadString(128); err != nil {
		return err
	}
	if p.Integrity, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Seed, err = buf.ReadVarLong(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *C2SSetStructureBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Action); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Mode); err != nil {
		return err
	}
	if err := buf.WriteString(p.Name); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.OffsetX); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.OffsetY); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.OffsetZ); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.SizeX); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.SizeY); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.SizeZ); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Mirror); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Rotation); err != nil {
		return err
	}
	if err := buf.WriteString(p.Metadata); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Integrity); err != nil {
		return err
	}
	if err := buf.WriteVarLong(p.Seed); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// C2SSetTestBlock represents "Set Test Block".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Test_Block
type C2SSetTestBlock struct {
	Position ns.Position
	Mode     ns.VarInt
	Message  ns.String
}

func (p *C2SSetTestBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Position, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Mode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Message, err = buf.ReadString(32767)
	return err
}

func (p *C2SSetTestBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Position); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Mode); err != nil {
		return err
	}
	return buf.WriteString(p.Message)
}

// C2SSignUpdate represents "Update Sign".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Sign
type C2SSignUpdate struct {
	Location ns.Position
	Slot     ns.VarInt
	Line1    ns.String
	Line2    ns.String
	Line3    ns.String
	Line4    ns.String
}

func (p *C2SSignUpdate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Line1, err = buf.ReadString(384); err != nil {
		return err
	}
	if p.Line2, err = buf.ReadString(384); err != nil {
		return err
	}
	if p.Line3, err = buf.ReadString(384); err != nil {
		return err
	}
	if p.Line4, err = buf.ReadString(384); err != nil {
		return err
	}
	p.Slot, err = buf.ReadVarInt()
	return err
}

func (p *C2SSignUpdate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteString(p.Line1); err != nil {
		return err
	}
	if err := buf.WriteString(p.Line2); err != nil {
		return err
	}
	if err := buf.WriteString(p.Line3); err != nil {
		return err
	}
	if err := buf.WriteString(p.Line4); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Slot)
}

// C2SPunch requests a main-hand air punch.
type C2SPunch struct{}

func (p *C2SPunch) Read(buf *ns.PacketBuffer) error { return nil }

func (p *C2SPunch) Write(buf *ns.PacketBuffer) error { return nil }

// C2STeleportToEntity represents "Teleport To Entity".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Teleport_To_Entity
type C2STeleportToEntity struct {
	TargetPlayer ns.UUID
}

func (p *C2STeleportToEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	p.TargetPlayer, err = buf.ReadUUID()
	return err
}

func (p *C2STeleportToEntity) Write(buf *ns.PacketBuffer) error {
	return buf.WriteUUID(p.TargetPlayer)
}

// C2STestInstanceBlockAction represents "Test Instance Block Action".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Test_Instance_Block_Action
type C2STestInstanceBlockAction struct {
	Position       ns.Position
	Action         ns.VarInt
	Test           ns.PrefixedOptional[ns.Identifier]
	SizeX          ns.VarInt
	SizeY          ns.VarInt
	SizeZ          ns.VarInt
	Rotation       ns.VarInt
	IgnoreEntities ns.Boolean
	Status         ns.VarInt
	ErrorMessage   ns.PrefixedOptional[ns.TextComponent]
}

func (p *C2STestInstanceBlockAction) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Position, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Action, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if err = p.Test.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.Identifier, error) {
		return b.ReadIdentifier()
	}); err != nil {
		return err
	}
	if p.SizeX, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SizeY, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SizeZ, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Rotation, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.IgnoreEntities, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.Status, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.ErrorMessage.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
		return b.ReadTextComponent()
	})
}

func (p *C2STestInstanceBlockAction) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Position); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Action); err != nil {
		return err
	}
	if err := p.Test.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.Identifier) error {
		return b.WriteIdentifier(v)
	}); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SizeX); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SizeY); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SizeZ); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Rotation); err != nil {
		return err
	}
	if err := buf.WriteBool(p.IgnoreEntities); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Status); err != nil {
		return err
	}
	return p.ErrorMessage.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.TextComponent) error {
		return b.WriteTextComponent(v)
	})
}

// C2SUseItemOn represents "Use Item On".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Use_Item_On
type C2SUseItemOn struct {
	Hand            ns.VarInt
	Location        ns.Position
	Face            ns.VarInt
	CursorPositionX ns.Float32
	CursorPositionY ns.Float32
	CursorPositionZ ns.Float32
	InsideBlock     ns.Boolean
	WorldBorderHit  ns.Boolean
	Sequence        ns.VarInt
}

func (p *C2SUseItemOn) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Hand, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Face, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.CursorPositionX, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.CursorPositionY, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.CursorPositionZ, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.InsideBlock, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.WorldBorderHit, err = buf.ReadBool(); err != nil {
		return err
	}
	p.Sequence, err = buf.ReadVarInt()
	return err
}

func (p *C2SUseItemOn) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Hand); err != nil {
		return err
	}
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Face); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.CursorPositionX); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.CursorPositionY); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.CursorPositionZ); err != nil {
		return err
	}
	if err := buf.WriteBool(p.InsideBlock); err != nil {
		return err
	}
	if err := buf.WriteBool(p.WorldBorderHit); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Sequence)
}

// C2SUseItem represents "Use Item".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Use_Item
type C2SUseItem struct {
	Hand     ns.VarInt
	Sequence ns.VarInt
	Yaw      ns.Float32
	Pitch    ns.Float32
}

func (p *C2SUseItem) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Hand, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Sequence, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Pitch, err = buf.ReadFloat32()
	return err
}

func (p *C2SUseItem) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Hand); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Sequence); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	return buf.WriteFloat32(p.Pitch)
}

// C2SCustomClickActionPlay represents "Custom Click Action (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Custom_Click_Action_(Play)
type C2SCustomClickActionPlay struct {
	ActionID ns.Identifier
	Payload  nbt.Tag
}

func (p *C2SCustomClickActionPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ActionID, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	// inline network NBT (no length prefix)
	p.Payload, err = buf.ReadNBT()
	return err
}

func (p *C2SCustomClickActionPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.ActionID); err != nil {
		return err
	}
	return buf.WriteNBT(p.Payload)
}

// C2SSetGameRule represents "Set Game Rule" (new in 26.1).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Game_Rule
type C2SSetGameRule struct {
	Entries []GameRuleSetEntry
}

// GameRuleSetEntry represents a game rule key-value pair to set.
type GameRuleSetEntry struct {
	Key   ns.Identifier
	Value ns.String
}

func (p *C2SSetGameRule) Read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "game rule", maxListCount)
	if err != nil {
		return err
	}
	p.Entries = make([]GameRuleSetEntry, count)
	for i := range p.Entries {
		if p.Entries[i].Key, err = buf.ReadIdentifier(); err != nil {
			return err
		}
		if p.Entries[i].Value, err = buf.ReadString(32767); err != nil {
			return err
		}
	}
	return nil
}

func (p *C2SSetGameRule) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Entries))); err != nil {
		return err
	}
	for _, e := range p.Entries {
		if err := buf.WriteIdentifier(e.Key); err != nil {
			return err
		}
		if err := buf.WriteString(e.Value); err != nil {
			return err
		}
	}
	return nil
}

// C2SSpectatorAction represents "Spectator Action" (renamed from "Spectate
// Entity" in 26.2; the entity id is now an optional VarInt).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Spectator_Action
type C2SSpectatorAction struct {
	// HasTarget indicates whether an entity is being spectated.
	HasTarget ns.Boolean
	// TargetEntityID is the spectated entity id (valid only when HasTarget).
	TargetEntityID ns.VarInt
}

// the entity id is encoded as an optional VarInt: 0 means "no target", and a
// value n > 0 encodes target id n-1.
func (p *C2SSpectatorAction) Read(buf *ns.PacketBuffer) error {
	v, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if v == 0 {
		p.HasTarget, p.TargetEntityID = false, 0
		return nil
	}
	p.HasTarget, p.TargetEntityID = true, v-1
	return nil
}

func (p *C2SSpectatorAction) Write(buf *ns.PacketBuffer) error {
	if !p.HasTarget {
		return buf.WriteVarInt(0)
	}
	return buf.WriteVarInt(p.TargetEntityID + 1)
}

// writeAcknowledged writes the 20-bit last-seen-messages acknowledgement set.
func writeAcknowledged(buf *ns.PacketBuffer, ack *ns.FixedBitSet) error {
	if ack == nil || len(ack.Bytes()) != 3 {
		return errors.New("acknowledged must be a 20-bit set")
	}
	return buf.WriteFixedByteArray(ack.Bytes())
}
