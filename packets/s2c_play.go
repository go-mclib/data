package packets

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/go-mclib/data/entities"
	"github.com/go-mclib/data/items"
	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

const (
	SignTextBack ns.VarInt = iota
	SignTextFront
)

const (
	ParticleRandomizationDefault ns.VarInt = iota
	ParticleRandomizationAlternative
	ParticleRandomizationAlternativeWithSpeed
)

const (
	SwingAnimationNone ns.VarInt = iota
	SwingAnimationWhack
	SwingAnimationStab
)

const (
	SwingMainHand ns.VarInt = iota
	SwingOffHand
)

// S2CAddTransientBlock renders a temporary block without changing the world.
type S2CAddTransientBlock struct {
	Location   ns.Position
	BlockState ns.VarInt
}

func (p *S2CAddTransientBlock) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.BlockState, err = buf.ReadVarInt()
	return err
}

func (p *S2CAddTransientBlock) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteVarInt(p.BlockState)
}

// S2CPostEffectsPlay replaces the active post-processing effects.
type S2CPostEffectsPlay struct {
	Effects ns.PrefixedArray[ns.Identifier]
}

func (p *S2CPostEffectsPlay) Read(buf *ns.PacketBuffer) error {
	return p.Effects.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.Identifier, error) {
		return b.ReadIdentifier()
	})
}

func (p *S2CPostEffectsPlay) Write(buf *ns.PacketBuffer) error {
	return p.Effects.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.Identifier) error {
		return b.WriteIdentifier(v)
	})
}

// S2CSwingAnimation plays a hand swing with an explicit type and duration.
type S2CSwingAnimation struct {
	EntityID ns.VarInt
	Hand     ns.VarInt
	Type     ns.VarInt
	Duration ns.VarInt
}

func (p *S2CSwingAnimation) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Hand, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Type, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Duration, err = buf.ReadVarInt()
	return err
}

func (p *S2CSwingAnimation) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Hand); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Type); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Duration)
}

func readPreviousGameMode(buf *ns.PacketBuffer) (ns.VarInt, error) {
	value, err := buf.ReadVarInt()
	if err != nil {
		return 0, err
	}
	if value < 0 || value > 4 {
		return 0, fmt.Errorf("invalid optional game mode %d", value)
	}
	return value - 1, nil
}

func writePreviousGameMode(buf *ns.PacketBuffer, value ns.VarInt) error {
	if value < -1 || value > 3 {
		return fmt.Errorf("invalid previous game mode %d", value)
	}
	return buf.WriteVarInt(value + 1)
}

// S2CBundleDelimiter represents "Bundle Delimiter".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Bundle_Delimiter
type S2CBundleDelimiter struct{}

func (p *S2CBundleDelimiter) Read(*ns.PacketBuffer) error  { return nil }
func (p *S2CBundleDelimiter) Write(*ns.PacketBuffer) error { return nil }

// S2CAddEntity represents "Spawn Entity".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Spawn_Entity
type S2CAddEntity struct {
	EntityID   ns.VarInt
	EntityUUID ns.UUID
	Type       ns.VarInt
	X          ns.Float64
	Y          ns.Float64
	Z          ns.Float64
	Velocity   ns.LpVec3
	Pitch      ns.Angle
	Yaw        ns.Angle
	HeadYaw    ns.Angle
	Data       ns.VarInt
}

func (p *S2CAddEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.EntityUUID, err = buf.ReadUUID(); err != nil {
		return err
	}
	if p.Type, err = buf.ReadVarInt(); err != nil {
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
	if p.Velocity, err = buf.ReadLpVec3(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadAngle(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadAngle(); err != nil {
		return err
	}
	if p.HeadYaw, err = buf.ReadAngle(); err != nil {
		return err
	}
	p.Data, err = buf.ReadVarInt()
	return err
}

func (p *S2CAddEntity) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteUUID(p.EntityUUID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Type); err != nil {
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
	if err := buf.WriteLpVec3(p.Velocity); err != nil {
		return err
	}
	if err := buf.WriteAngle(p.Pitch); err != nil {
		return err
	}
	if err := buf.WriteAngle(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteAngle(p.HeadYaw); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Data)
}

// S2CAddEntityMotion adds an impulse to the entity's existing velocity.
type S2CAddEntityMotion struct {
	EntityID ns.VarInt
	Impulse  ns.LpVec3
}

func (p *S2CAddEntityMotion) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Impulse, err = buf.ReadLpVec3()
	return err
}

func (p *S2CAddEntityMotion) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteLpVec3(p.Impulse)
}

// Animate no longer carries hand-swing animations; use S2CSwingAnimation.
const (
	AnimateWakeUp ns.Uint8 = iota
	AnimateCriticalHit
	AnimateMagicCriticalHit
)

// S2CAnimate represents "Entity Animation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Entity_Animation
type S2CAnimate struct {
	EntityID  ns.VarInt
	Animation ns.Uint8
}

func (p *S2CAnimate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Animation, err = buf.ReadUint8()
	return err
}

func (p *S2CAnimate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteUint8(p.Animation)
}

// S2CAwardStats represents "Award Statistics".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Award_Statistics
type S2CAwardStats struct {
	Statistics []Statistic
}

type Statistic struct {
	CategoryID  ns.VarInt
	StatisticID ns.VarInt
	Value       ns.VarInt
}

func (p *S2CAwardStats) Read(buf *ns.PacketBuffer) error {
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 1<<20 {
		return fmt.Errorf("invalid statistic count %d", count)
	}
	p.Statistics = make([]Statistic, count)
	for i := range p.Statistics {
		if p.Statistics[i].CategoryID, err = buf.ReadVarInt(); err != nil {
			return err
		}
		if p.Statistics[i].StatisticID, err = buf.ReadVarInt(); err != nil {
			return err
		}
		if p.Statistics[i].Value, err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CAwardStats) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Statistics))); err != nil {
		return err
	}
	for _, statistic := range p.Statistics {
		if err := buf.WriteVarInt(statistic.CategoryID); err != nil {
			return err
		}
		if err := buf.WriteVarInt(statistic.StatisticID); err != nil {
			return err
		}
		if err := buf.WriteVarInt(statistic.Value); err != nil {
			return err
		}
	}
	return nil
}

// S2CBlockChangedAck represents "Acknowledge Block Change".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Acknowledge_Block_Change
type S2CBlockChangedAck struct {
	SequenceID ns.VarInt
}

func (p *S2CBlockChangedAck) Read(buf *ns.PacketBuffer) error {
	var err error
	p.SequenceID, err = buf.ReadVarInt()
	return err
}

func (p *S2CBlockChangedAck) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.SequenceID)
}

// S2CBlockDestruction represents "Set Block Destroy Stage".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Block_Destroy_Stage
type S2CBlockDestruction struct {
	EntityID     ns.VarInt
	Location     ns.Position
	DestroyStage ns.Uint8
}

func (p *S2CBlockDestruction) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.DestroyStage, err = buf.ReadUint8()
	return err
}

func (p *S2CBlockDestruction) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteUint8(p.DestroyStage)
}

// S2CBlockEntityData represents "Block Entity Data".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Block_Entity_Data
type S2CBlockEntityData struct {
	Location ns.Position
	Type     ns.VarInt
	NBTData  nbt.Tag
}

func (p *S2CBlockEntityData) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Type, err = buf.ReadVarInt(); err != nil {
		return err
	}
	// inline network NBT (no length prefix)
	p.NBTData, err = buf.ReadNBT()
	return err
}

func (p *S2CBlockEntityData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Type); err != nil {
		return err
	}
	return buf.WriteNBT(p.NBTData)
}

// S2CBlockEvent represents "Block Action".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Block_Action
type S2CBlockEvent struct {
	Location        ns.Position
	ActionID        ns.Uint8
	ActionParameter ns.Uint8
	BlockType       ns.VarInt
}

func (p *S2CBlockEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.ActionID, err = buf.ReadUint8(); err != nil {
		return err
	}
	if p.ActionParameter, err = buf.ReadUint8(); err != nil {
		return err
	}
	p.BlockType, err = buf.ReadVarInt()
	return err
}

func (p *S2CBlockEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteUint8(p.ActionID); err != nil {
		return err
	}
	if err := buf.WriteUint8(p.ActionParameter); err != nil {
		return err
	}
	return buf.WriteVarInt(p.BlockType)
}

// S2CBlockUpdate represents "Block Update".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Block_Update
type S2CBlockUpdate struct {
	Location ns.Position
	BlockID  ns.VarInt
}

func (p *S2CBlockUpdate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.BlockID, err = buf.ReadVarInt()
	return err
}

func (p *S2CBlockUpdate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteVarInt(p.BlockID)
}

type BossEventActionEnum ns.VarInt

const (
	BossEventActionAdd = iota
	BossEventActionRemove
	BossEventActionUpdateHealth
	BossEventActionUpdateTitle
	BossEventActionUpdateStyle
	BossEventActionUpdateFlags
)

// S2CBossEvent represents "Boss Bar".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Boss_Bar
type S2CBossEvent struct {
	UUID   ns.UUID
	Action BossEventActionEnum
	Data   ns.ByteArray
}

func (p *S2CBossEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.UUID, err = buf.ReadUUID(); err != nil {
		return err
	}
	if action, err := buf.ReadVarInt(); err != nil {
		return err
	} else {
		p.Action = BossEventActionEnum(action)
	}
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *S2CBossEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUUID(p.UUID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(p.Action)); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

type BossEventActionAddData struct {
	Title    ns.TextComponent
	Health   ns.Float32
	Color    ns.VarInt
	Division ns.VarInt
	// bit mask: 0x01 darken sky, 0x02 dragon bar (boss music), 0x04 create fog
	Flags ns.Uint8
}

func (d *BossEventActionAddData) Read(buf *ns.PacketBuffer) error {
	var err error
	if d.Title, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	if d.Health, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if d.Color, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if d.Division, err = buf.ReadVarInt(); err != nil {
		return err
	}
	d.Flags, err = buf.ReadUint8()
	return err
}

func (d *BossEventActionAddData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(d.Title); err != nil {
		return err
	}
	if err := buf.WriteFloat32(d.Health); err != nil {
		return err
	}
	if err := buf.WriteVarInt(d.Color); err != nil {
		return err
	}
	if err := buf.WriteVarInt(d.Division); err != nil {
		return err
	}
	return buf.WriteUint8(d.Flags)
}

// DataActionAdd decodes Data assuming action 0 (Add).
func (p *S2CBossEvent) DataActionAdd() (BossEventActionAddData, error) {
	var data BossEventActionAddData
	err := data.Read(ns.NewReader(p.Data))
	return data, err
}

type BossEventActionUpdateHealthData struct {
	Health ns.Float32
}

func (d *BossEventActionUpdateHealthData) Read(buf *ns.PacketBuffer) error {
	var err error
	d.Health, err = buf.ReadFloat32()
	return err
}

func (d *BossEventActionUpdateHealthData) Write(buf *ns.PacketBuffer) error {
	return buf.WriteFloat32(d.Health)
}

// DataActionUpdateHealth decodes Data assuming action 2 (Update Health).
func (p *S2CBossEvent) DataActionUpdateHealth() (BossEventActionUpdateHealthData, error) {
	var data BossEventActionUpdateHealthData
	err := data.Read(ns.NewReader(p.Data))
	return data, err
}

type BossEventActionUpdateTitleData struct {
	Title ns.TextComponent
}

func (d *BossEventActionUpdateTitleData) Read(buf *ns.PacketBuffer) error {
	var err error
	d.Title, err = buf.ReadTextComponent()
	return err
}

func (d *BossEventActionUpdateTitleData) Write(buf *ns.PacketBuffer) error {
	return buf.WriteTextComponent(d.Title)
}

// DataActionUpdateTitle decodes Data assuming action 3 (Update Title).
func (p *S2CBossEvent) DataActionUpdateTitle() (BossEventActionUpdateTitleData, error) {
	var data BossEventActionUpdateTitleData
	err := data.Read(ns.NewReader(p.Data))
	return data, err
}

type BossEventActionUpdateStyleData struct {
	Color    ns.VarInt
	Division ns.VarInt
}

func (d *BossEventActionUpdateStyleData) Read(buf *ns.PacketBuffer) error {
	var err error
	if d.Color, err = buf.ReadVarInt(); err != nil {
		return err
	}
	d.Division, err = buf.ReadVarInt()
	return err
}

func (d *BossEventActionUpdateStyleData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(d.Color); err != nil {
		return err
	}
	return buf.WriteVarInt(d.Division)
}

// DataActionUpdateStyle decodes Data assuming action 4 (Update Style).
func (p *S2CBossEvent) DataActionUpdateStyle() (BossEventActionUpdateStyleData, error) {
	var data BossEventActionUpdateStyleData
	err := data.Read(ns.NewReader(p.Data))
	return data, err
}

type BossEventActionUpdateFlagsData struct {
	// bit mask: 0x01 darken sky, 0x02 dragon bar (boss music), 0x04 create fog
	Flags ns.Uint8
}

func (d *BossEventActionUpdateFlagsData) Read(buf *ns.PacketBuffer) error {
	var err error
	d.Flags, err = buf.ReadUint8()
	return err
}

func (d *BossEventActionUpdateFlagsData) Write(buf *ns.PacketBuffer) error {
	return buf.WriteUint8(d.Flags)
}

// DataActionUpdateFlags decodes Data assuming action 5 (Update Flags).
func (p *S2CBossEvent) DataActionUpdateFlags() (BossEventActionUpdateFlagsData, error) {
	var data BossEventActionUpdateFlagsData
	err := data.Read(ns.NewReader(p.Data))
	return data, err
}

// S2CChangeDifficulty represents "Change Difficulty".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Change_Difficulty
type S2CChangeDifficulty struct {
	Difficulty       ns.Uint8
	DifficultyLocked ns.Boolean
}

func (p *S2CChangeDifficulty) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Difficulty, err = buf.ReadUint8(); err != nil {
		return err
	}
	p.DifficultyLocked, err = buf.ReadBool()
	return err
}

func (p *S2CChangeDifficulty) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUint8(p.Difficulty); err != nil {
		return err
	}
	return buf.WriteBool(p.DifficultyLocked)
}

// S2CChunkBatchFinished represents "Chunk Batch Finished".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chunk_Batch_Finished
type S2CChunkBatchFinished struct {
	BatchSize ns.VarInt
}

func (p *S2CChunkBatchFinished) Read(buf *ns.PacketBuffer) error {
	var err error
	p.BatchSize, err = buf.ReadVarInt()
	return err
}

func (p *S2CChunkBatchFinished) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.BatchSize)
}

// S2CChunkBatchStart represents "Chunk Batch Start".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chunk_Batch_Start
type S2CChunkBatchStart struct{}

func (p *S2CChunkBatchStart) Read(*ns.PacketBuffer) error  { return nil }
func (p *S2CChunkBatchStart) Write(*ns.PacketBuffer) error { return nil }

// ChunkBiomeData holds one column's section palettes in ascending Y order.
type ChunkBiomeData struct {
	X, Z int32
	Data ns.ByteArray
}

// S2CChunksBiomes replaces the biome palettes of already loaded columns.
type S2CChunksBiomes struct {
	Chunks ns.PrefixedArray[ChunkBiomeData]
}

const maxBiomeBytes = 2 << 20

func (p *S2CChunksBiomes) Read(buf *ns.PacketBuffer) error {
	return p.Chunks.DecodeWith(buf, func(b *ns.PacketBuffer) (ChunkBiomeData, error) {
		pos, err := b.ReadInt64()
		if err != nil {
			return ChunkBiomeData{}, err
		}
		data, err := b.ReadByteArray(maxBiomeBytes)
		return ChunkBiomeData{X: int32(pos), Z: int32(pos >> 32), Data: data}, err
	})
}

func (p *S2CChunksBiomes) Write(buf *ns.PacketBuffer) error {
	return p.Chunks.EncodeWith(buf, func(b *ns.PacketBuffer, c ChunkBiomeData) error {
		if len(c.Data) > maxBiomeBytes {
			return fmt.Errorf("biome data exceeds %d bytes", maxBiomeBytes)
		}
		if err := b.WriteInt64(ns.Int64(uint32(c.X)) | ns.Int64(c.Z)<<32); err != nil {
			return err
		}
		return b.WriteByteArray(c.Data)
	})
}

// S2CClearTitles represents "Clear Titles".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Clear_Titles
type S2CClearTitles struct {
	Reset ns.Boolean
}

func (p *S2CClearTitles) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Reset, err = buf.ReadBool()
	return err
}

func (p *S2CClearTitles) Write(buf *ns.PacketBuffer) error {
	return buf.WriteBool(p.Reset)
}

// S2CCommandSuggestions represents "Command Suggestions Response".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Command_Suggestions_Response
type S2CCommandSuggestions struct {
	TransactionID ns.VarInt
	Start         ns.VarInt // UTF-16 code units in the original request
	Length        ns.VarInt // UTF-16 code units to replace
	Matches       []CommandSuggestion
}

// CommandSuggestion is one server-provided replacement and optional tooltip.
type CommandSuggestion struct {
	Text    ns.String
	Tooltip ns.PrefixedOptional[ns.TextComponent]
}

func (p *S2CCommandSuggestions) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TransactionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Start, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Length, err = buf.ReadVarInt(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 65536 {
		return fmt.Errorf("invalid command suggestion count %d", count)
	}
	p.Matches = make([]CommandSuggestion, count)
	for i := range p.Matches {
		entry := &p.Matches[i]
		if entry.Text, err = buf.ReadString(32767); err != nil {
			return err
		}
		if err := entry.Tooltip.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
			return b.ReadTextComponent()
		}); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CCommandSuggestions) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TransactionID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Start); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Length); err != nil {
		return err
	}
	if len(p.Matches) > 65536 {
		return fmt.Errorf("too many command suggestions: %d", len(p.Matches))
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Matches))); err != nil {
		return err
	}
	for _, entry := range p.Matches {
		if err := buf.WriteString(entry.Text); err != nil {
			return err
		}
		if err := entry.Tooltip.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.TextComponent) error {
			return b.WriteTextComponent(v)
		}); err != nil {
			return err
		}
	}
	return nil
}

// S2CCommandsPlay replaces the player's command graph during play.
type S2CCommandsPlay struct {
	Nodes     []CommandNode
	RootIndex ns.VarInt
}

func (p *S2CCommandsPlay) Read(buf *ns.PacketBuffer) error {
	return p.read(buf)
}

func (p *S2CCommandsPlay) Write(buf *ns.PacketBuffer) error {
	return p.write(buf)
}

// S2CContainerClose represents "Close Container".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Close_Container
type S2CContainerClose struct {
	WindowID ns.VarInt
}

func (p *S2CContainerClose) Read(buf *ns.PacketBuffer) error {
	var err error
	p.WindowID, err = buf.ReadVarInt()
	return err
}

func (p *S2CContainerClose) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.WindowID)
}

// S2CContainerSetContent represents "Set Container Content".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Container_Content
type S2CContainerSetContent struct {
	WindowID    ns.VarInt
	StateID     ns.VarInt
	Slots       []ns.Slot
	CarriedItem ns.Slot
}

func (p *S2CContainerSetContent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.StateID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	slotCount, err := readCount(buf, "slot", maxListCount)
	if err != nil {
		return err
	}
	p.Slots = make([]ns.Slot, slotCount)
	for i := range p.Slots {
		if p.Slots[i], err = buf.ReadSlot(items.Decoder()); err != nil {
			return err
		}
	}
	p.CarriedItem, err = buf.ReadSlot(items.Decoder())
	return err
}

func (p *S2CContainerSetContent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.StateID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Slots))); err != nil {
		return err
	}
	for _, slot := range p.Slots {
		if err := buf.WriteSlot(slot); err != nil {
			return err
		}
	}
	return buf.WriteSlot(p.CarriedItem)
}

// S2CContainerSetData represents "Set Container Property".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Container_Property
type S2CContainerSetData struct {
	WindowID ns.VarInt
	Property ns.Int16
	Value    ns.Int16
}

func (p *S2CContainerSetData) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Property, err = buf.ReadInt16(); err != nil {
		return err
	}
	p.Value, err = buf.ReadInt16()
	return err
}

func (p *S2CContainerSetData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteInt16(p.Property); err != nil {
		return err
	}
	return buf.WriteInt16(p.Value)
}

// S2CContainerSetSlot represents "Set Container Slot".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Container_Slot
type S2CContainerSetSlot struct {
	WindowID ns.VarInt
	StateID  ns.VarInt
	Slot     ns.Int16
	SlotData ns.Slot
}

func (p *S2CContainerSetSlot) Read(buf *ns.PacketBuffer) error {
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
	p.SlotData, err = buf.ReadSlot(items.Decoder())
	return err
}

func (p *S2CContainerSetSlot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.StateID); err != nil {
		return err
	}
	if err := buf.WriteInt16(p.Slot); err != nil {
		return err
	}
	return buf.WriteSlot(p.SlotData)
}

// S2CCookieRequestPlay represents "Cookie Request (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Cookie_Request_(Play)
type S2CCookieRequestPlay struct {
	Key ns.Identifier
}

func (p *S2CCookieRequestPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Key, err = buf.ReadIdentifier()
	return err
}

func (p *S2CCookieRequestPlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteIdentifier(p.Key)
}

// S2CCooldown represents "Set Cooldown".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Cooldown
type S2CCooldown struct {
	CooldownGroup ns.Identifier
	CooldownTicks ns.VarInt
}

func (p *S2CCooldown) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.CooldownGroup, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	p.CooldownTicks, err = buf.ReadVarInt()
	return err
}

func (p *S2CCooldown) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.CooldownGroup); err != nil {
		return err
	}
	return buf.WriteVarInt(p.CooldownTicks)
}

// S2CCustomChatCompletions represents "Chat Suggestions".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chat_Suggestions
type S2CCustomChatCompletions struct {
	Action  ns.VarInt
	Entries ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CCustomChatCompletions) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Action, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Entries, err = buf.ReadRemaining()
	return err
}

func (p *S2CCustomChatCompletions) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Action); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Entries)
}

// S2CCustomPayloadPlay represents "Clientbound Plugin Message (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Clientbound_Plugin_Message_(Play)
type S2CCustomPayloadPlay struct {
	Channel ns.Identifier
	Data    ns.ByteArray
}

func (p *S2CCustomPayloadPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Channel, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *S2CCustomPayloadPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.Channel); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

// S2CDamageEvent represents "Damage Event".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Damage_Event
type S2CDamageEvent struct {
	EntityID       ns.VarInt
	SourceTypeID   ns.VarInt
	SourceCauseID  ns.VarInt
	SourceDirectID ns.VarInt
	SourcePosition ns.PrefixedOptional[[3]ns.Float64]
}

func (p *S2CDamageEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SourceTypeID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SourceCauseID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SourceDirectID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.SourcePosition.DecodeWith(buf, func(b *ns.PacketBuffer) (pos [3]ns.Float64, err error) {
		for i := range pos {
			if pos[i], err = b.ReadFloat64(); err != nil {
				return pos, err
			}
		}
		return pos, nil
	})
}

func (p *S2CDamageEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SourceTypeID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SourceCauseID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SourceDirectID); err != nil {
		return err
	}
	return p.SourcePosition.EncodeWith(buf, func(b *ns.PacketBuffer, pos [3]ns.Float64) error {
		for _, v := range pos {
			if err := b.WriteFloat64(v); err != nil {
				return err
			}
		}
		return nil
	})
}

// S2CDebugBlockValue represents "Debug Block Value".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Block_Value
type S2CDebugBlockValue struct {
	Location ns.Position
	Update   ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CDebugBlockValue) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.Update, err = buf.ReadRemaining()
	return err
}

func (p *S2CDebugBlockValue) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Update)
}

// S2CDebugChunkValue represents "Debug Chunk Value".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Chunk_Value
type S2CDebugChunkValue struct {
	ChunkZ ns.Int32
	ChunkX ns.Int32
	Update ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CDebugChunkValue) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkZ, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.ChunkX, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.Update, err = buf.ReadRemaining()
	return err
}

func (p *S2CDebugChunkValue) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.ChunkZ); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.ChunkX); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Update)
}

// S2CDebugEntityValue represents "Debug Entity Value".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Entity_Value
type S2CDebugEntityValue struct {
	EntityID ns.VarInt
	Update   ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CDebugEntityValue) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Update, err = buf.ReadRemaining()
	return err
}

func (p *S2CDebugEntityValue) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Update)
}

// S2CDebugEvent represents "Debug Event".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Event
type S2CDebugEvent struct {
	Event ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CDebugEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Event, err = buf.ReadRemaining()
	return err
}

func (p *S2CDebugEvent) Write(buf *ns.PacketBuffer) error {
	return buf.WriteFixedByteArray(p.Event)
}

// S2CDebugSample represents "Debug Sample".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Debug_Sample
type S2CDebugSample struct {
	Sample     []ns.Int64
	SampleType ns.VarInt
}

func (p *S2CDebugSample) Read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "debug sample", maxListCount)
	if err != nil {
		return err
	}
	p.Sample = make([]ns.Int64, count)
	for i := range p.Sample {
		if p.Sample[i], err = buf.ReadInt64(); err != nil {
			return err
		}
	}
	p.SampleType, err = buf.ReadVarInt()
	return err
}

func (p *S2CDebugSample) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Sample))); err != nil {
		return err
	}
	for _, v := range p.Sample {
		if err := buf.WriteInt64(v); err != nil {
			return err
		}
	}
	return buf.WriteVarInt(p.SampleType)
}

// S2CDeleteChat represents "Delete Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Delete_Message
type S2CDeleteChat struct {
	MessageID ns.VarInt
	Signature ns.ByteArray
}

func (p *S2CDeleteChat) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.MessageID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.MessageID == 0 {
		p.Signature, err = buf.ReadFixedByteArray(256)
	}
	return err
}

func (p *S2CDeleteChat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.MessageID); err != nil {
		return err
	}
	if p.MessageID == 0 {
		if len(p.Signature) != 256 {
			return fmt.Errorf("full signature must be 256 bytes, got %d", len(p.Signature))
		}
		return buf.WriteFixedByteArray(p.Signature)
	}
	return nil
}

// S2CDisconnectPlay represents "Disconnect (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Disconnect_(Play)
type S2CDisconnectPlay struct {
	Reason ns.TextComponent
}

func (p *S2CDisconnectPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Reason, err = buf.ReadTextComponent()
	return err
}

func (p *S2CDisconnectPlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteTextComponent(p.Reason)
}

// S2CDisguisedChat represents "Disguised Chat Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Disguised_Chat_Message
type S2CDisguisedChat struct {
	Message  ns.TextComponent
	ChatType ChatTypeBound
}

func (p *S2CDisguisedChat) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Message, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	return p.ChatType.read(buf)
}

func (p *S2CDisguisedChat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.Message); err != nil {
		return err
	}
	return p.ChatType.write(buf)
}

// S2CEntityEvent represents "Entity Event".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Entity_Event
type S2CEntityEvent struct {
	EntityID     ns.Int32
	EntityStatus ns.Int8
}

func (p *S2CEntityEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.EntityStatus, err = buf.ReadInt8()
	return err
}

func (p *S2CEntityEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.EntityID); err != nil {
		return err
	}
	return buf.WriteInt8(p.EntityStatus)
}

// S2CEntityPositionSync represents "Teleport Entity".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Teleport_Entity
type S2CEntityPositionSync struct {
	EntityID ns.VarInt
	Path     PositionPath
	Yaw      ns.Float32
	Pitch    ns.Float32
	HeadYaw  ns.Float32
	OnGround ns.Boolean
}

func (p *S2CEntityPositionSync) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if err = p.Path.Read(buf); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.HeadYaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.OnGround, err = buf.ReadBool()
	return err
}

func (p *S2CEntityPositionSync) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := p.Path.Write(buf); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.HeadYaw); err != nil {
		return err
	}
	return buf.WriteBool(p.OnGround)
}

// ParticleOptions holds the particle registry ID and its unframed option bytes.
type ParticleOptions struct {
	ParticleID ns.VarInt
	Data       ns.ByteArray
}

func readParticleOptions(buf *ns.PacketBuffer) (ParticleOptions, error) {
	options := ns.NewWriter()
	if err := entities.CopyParticle(buf, options); err != nil {
		return ParticleOptions{}, err
	}
	r := bytes.NewReader(options.Bytes())
	id, err := ns.NewReaderFrom(r).ReadVarInt()
	if err != nil {
		return ParticleOptions{}, err
	}
	p := ParticleOptions{ParticleID: id}
	if r.Len() > 0 {
		p.Data = options.Bytes()[options.Len()-r.Len():]
	}
	return p, nil
}

func writeParticleOptions(buf *ns.PacketBuffer, p ParticleOptions) error {
	if err := buf.WriteVarInt(p.ParticleID); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

// ExplosionParticleInfo is a weighted particle emitted by affected blocks.
type ExplosionParticleInfo struct {
	Particle ParticleOptions
	Scaling  ns.Float32
	Speed    ns.Float32
	Weight   ns.VarInt
}

func readExplosionParticle(buf *ns.PacketBuffer) (p ExplosionParticleInfo, err error) {
	if p.Particle, err = readParticleOptions(buf); err != nil {
		return p, err
	}
	if p.Scaling, err = buf.ReadFloat32(); err != nil {
		return p, err
	}
	if p.Speed, err = buf.ReadFloat32(); err != nil {
		return p, err
	}
	p.Weight, err = buf.ReadVarInt()
	return p, err
}

func writeExplosionParticle(buf *ns.PacketBuffer, p ExplosionParticleInfo) error {
	if err := writeParticleOptions(buf, p.Particle); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Scaling); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Speed); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Weight)
}

// S2CExplode carries the blast effects. Knockback arrives separately in S2CAddEntityMotion.
type S2CExplode struct {
	X                 ns.Float64
	Y                 ns.Float64
	Z                 ns.Float64
	Radius            ns.Float32
	BlockCount        ns.Int32
	ExplosionParticle ns.PrefixedOptional[ParticleOptions]
	ExplosionSound    ns.PrefixedOptional[ns.SoundEvent]
	BlockParticles    ns.PrefixedArray[ExplosionParticleInfo]
}

func (p *S2CExplode) validateWeights() error {
	var total int64
	for i := range p.BlockParticles {
		weight := p.BlockParticles[i].Weight
		total += int64(weight)
		if weight < 0 || total > 1<<31-1 {
			return fmt.Errorf("invalid explosion particle weight %d at index %d (sum %d)", weight, i, total)
		}
	}
	return nil
}

func (p *S2CExplode) Read(buf *ns.PacketBuffer) error {
	*p = S2CExplode{}
	var err error
	if p.X, p.Y, p.Z, err = readPathCoordinates(buf); err != nil {
		return err
	}
	if p.Radius, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.BlockCount, err = buf.ReadInt32(); err != nil {
		return err
	}
	if err = p.ExplosionParticle.DecodeWith(buf, readParticleOptions); err != nil {
		return err
	}
	if err = p.ExplosionSound.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.SoundEvent, error) {
		var sound ns.SoundEvent
		err := sound.Decode(b)
		return sound, err
	}); err != nil {
		return err
	}
	if err = p.BlockParticles.DecodeWith(buf, readExplosionParticle); err != nil {
		return err
	}
	return p.validateWeights()
}

func (p *S2CExplode) Write(buf *ns.PacketBuffer) error {
	if err := p.validateWeights(); err != nil {
		return err
	}
	if err := writePathCoordinates(buf, p.X, p.Y, p.Z); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Radius); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.BlockCount); err != nil {
		return err
	}
	if err := p.ExplosionParticle.EncodeWith(buf, writeParticleOptions); err != nil {
		return err
	}
	if err := p.ExplosionSound.EncodeWith(buf, func(b *ns.PacketBuffer, sound ns.SoundEvent) error {
		return sound.Encode(b)
	}); err != nil {
		return err
	}
	return p.BlockParticles.EncodeWith(buf, writeExplosionParticle)
}

// S2CForgetLevelChunk represents "Unload Chunk".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Unload_Chunk
type S2CForgetLevelChunk struct {
	ChunkZ ns.Int32
	ChunkX ns.Int32
}

func (p *S2CForgetLevelChunk) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkZ, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.ChunkX, err = buf.ReadInt32()
	return err
}

func (p *S2CForgetLevelChunk) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.ChunkZ); err != nil {
		return err
	}
	return buf.WriteInt32(p.ChunkX)
}

// S2CGameEvent represents "Game Event".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Game_Event
type S2CGameEvent struct {
	Event ns.Uint8
	Value ns.Float32
}

// S2CGameEvent event ids (vanilla ClientboundGameEventPacket.Type).
const (
	GameEventNoRespawnBlockAvailable ns.Uint8 = iota
	GameEventStartRaining
	GameEventStopRaining
	GameEventChangeGameMode
	GameEventWinGame
	GameEventDemoEvent
	GameEventPlayArrowHitSound
	GameEventRainLevelChange
	GameEventThunderLevelChange
	GameEventPufferFishSting
	GameEventGuardianElderEffect
	GameEventImmediateRespawn
	GameEventLimitedCrafting
	GameEventLevelChunksLoadStart
)

func (p *S2CGameEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Event, err = buf.ReadUint8(); err != nil {
		return err
	}
	p.Value, err = buf.ReadFloat32()
	return err
}

func (p *S2CGameEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUint8(p.Event); err != nil {
		return err
	}
	return buf.WriteFloat32(p.Value)
}

// S2CGameTestHighlightPos represents "Game Test Highlight Position" (debug packet).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Hitboxes
type S2CGameTestHighlightPos struct {
	Data ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CGameTestHighlightPos) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *S2CGameTestHighlightPos) Write(buf *ns.PacketBuffer) error {
	return buf.WriteFixedByteArray(p.Data)
}

// S2CMountScreenOpen represents "Open Mount Screen".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Open_Horse_Screen
type S2CMountScreenOpen struct {
	WindowID              ns.VarInt
	InventoryColumnsCount ns.VarInt
	EntityID              ns.Int32
}

func (p *S2CMountScreenOpen) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.InventoryColumnsCount, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.EntityID, err = buf.ReadInt32()
	return err
}

func (p *S2CMountScreenOpen) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.InventoryColumnsCount); err != nil {
		return err
	}
	return buf.WriteInt32(p.EntityID)
}

// S2CHurtAnimation represents "Hurt Animation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Hurt_Animation
type S2CHurtAnimation struct {
	EntityID ns.VarInt
	Yaw      ns.Float32
}

func (p *S2CHurtAnimation) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Yaw, err = buf.ReadFloat32()
	return err
}

func (p *S2CHurtAnimation) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteFloat32(p.Yaw)
}

// S2CInitializeBorder represents "Initialize World Border".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Initialize_World_Border
type S2CInitializeBorder struct {
	X                      ns.Float64
	Z                      ns.Float64
	OldDiameter            ns.Float64
	NewDiameter            ns.Float64
	Speed                  ns.VarLong
	PortalTeleportBoundary ns.VarInt
	WarningBlocks          ns.VarInt
	WarningTime            ns.VarInt
}

func (p *S2CInitializeBorder) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Z, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.OldDiameter, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.NewDiameter, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Speed, err = buf.ReadVarLong(); err != nil {
		return err
	}
	if p.PortalTeleportBoundary, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.WarningBlocks, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.WarningTime, err = buf.ReadVarInt()
	return err
}

func (p *S2CInitializeBorder) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.Z); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.OldDiameter); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.NewDiameter); err != nil {
		return err
	}
	if err := buf.WriteVarLong(p.Speed); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.PortalTeleportBoundary); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.WarningBlocks); err != nil {
		return err
	}
	return buf.WriteVarInt(p.WarningTime)
}

// S2CKeepAlivePlay represents "Clientbound Keep Alive (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Clientbound_Keep_Alive_(Play)
type S2CKeepAlivePlay struct {
	KeepAliveID ns.Int64
}

func (p *S2CKeepAlivePlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.KeepAliveID, err = buf.ReadInt64()
	return err
}

func (p *S2CKeepAlivePlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt64(p.KeepAliveID)
}

// S2CLevelChunkWithLight represents "Chunk Data and Update Light".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Chunk_Data_And_Update_Light
type S2CLevelChunkWithLight struct {
	ChunkX    ns.Int32
	ChunkZ    ns.Int32
	ChunkData ns.ChunkData
	LightData ns.LightData
}

func (p *S2CLevelChunkWithLight) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkX, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.ChunkZ, err = buf.ReadInt32(); err != nil {
		return err
	}
	if err := p.ChunkData.Decode(buf); err != nil {
		return err
	}
	return p.LightData.Decode(buf)
}

func (p *S2CLevelChunkWithLight) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.ChunkX); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.ChunkZ); err != nil {
		return err
	}
	if err := p.ChunkData.Encode(buf); err != nil {
		return err
	}
	return p.LightData.Encode(buf)
}

// S2CLevelEvent represents "World Event".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#World_Event
type S2CLevelEvent struct {
	Event                 ns.Int32
	Location              ns.Position
	Data                  ns.Int32
	DisableRelativeVolume ns.Boolean
}

func (p *S2CLevelEvent) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Event, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Data, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.DisableRelativeVolume, err = buf.ReadBool()
	return err
}

func (p *S2CLevelEvent) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.Event); err != nil {
		return err
	}
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.Data); err != nil {
		return err
	}
	return buf.WriteBool(p.DisableRelativeVolume)
}

// S2CLevelParticles represents "Particle".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Particle
type S2CLevelParticles struct {
	LongDistance      ns.Boolean
	AlwaysVisible     ns.Boolean
	X                 ns.Float64
	Y                 ns.Float64
	Z                 ns.Float64
	OffsetX           ns.Float32
	OffsetY           ns.Float32
	OffsetZ           ns.Float32
	MaxSpeedX         ns.Float32
	MaxSpeedY         ns.Float32
	MaxSpeedZ         ns.Float32
	ParticleCount     ns.VarInt
	RandomizationType ns.VarInt
	ParticleID        ns.VarInt
	Data              ns.ByteArray
}

func (p *S2CLevelParticles) Read(buf *ns.PacketBuffer) error {
	options, err := readParticleOptions(buf)
	if err != nil {
		return err
	}
	p.ParticleID, p.Data = options.ParticleID, options.Data
	if p.LongDistance, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.AlwaysVisible, err = buf.ReadBool(); err != nil {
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
	if p.OffsetX, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.OffsetY, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.OffsetZ, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.MaxSpeedX, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.MaxSpeedY, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.MaxSpeedZ, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.ParticleCount, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.RandomizationType, err = buf.ReadVarInt()
	return err
}

func (p *S2CLevelParticles) Write(buf *ns.PacketBuffer) error {
	if err := writeParticleOptions(buf, ParticleOptions{ParticleID: p.ParticleID, Data: p.Data}); err != nil {
		return err
	}
	if err := buf.WriteBool(p.LongDistance); err != nil {
		return err
	}
	if err := buf.WriteBool(p.AlwaysVisible); err != nil {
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
	if err := buf.WriteFloat32(p.OffsetX); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.OffsetY); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.OffsetZ); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.MaxSpeedX); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.MaxSpeedY); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.MaxSpeedZ); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ParticleCount); err != nil {
		return err
	}
	return buf.WriteVarInt(p.RandomizationType)
}

// S2CLightUpdate represents "Update Light".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Light
type S2CLightUpdate struct {
	ChunkX    ns.VarInt
	ChunkZ    ns.VarInt
	LightData ns.LightData
}

func (p *S2CLightUpdate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkX, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ChunkZ, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.LightData.Decode(buf)
}

func (p *S2CLightUpdate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.ChunkX); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ChunkZ); err != nil {
		return err
	}
	return p.LightData.Encode(buf)
}

// S2CLogin represents "Login (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Login_(Play)
type S2CLogin struct {
	EntityID            ns.Int32
	IsHardcore          ns.Boolean
	DimensionNames      ns.PrefixedArray[ns.Identifier]
	MaxPlayers          ns.VarInt
	ViewDistance        ns.VarInt
	SimulationDistance  ns.VarInt
	ReducedDebugInfo    ns.Boolean
	EnableRespawnScreen ns.Boolean
	DoLimitedCrafting   ns.Boolean
	DimensionType       ns.VarInt
	DimensionName       ns.Identifier
	GameMode            ns.VarInt
	PreviousGameMode    ns.VarInt // -1 means absent; encoded as OPTIONAL_VAR_INT.
	IsFlat              ns.Boolean
	DeathLocation       ns.PrefixedOptional[ns.GlobalPos]
	PortalCooldown      ns.VarInt
	SeaLevel            ns.VarInt
	// OnlineMode reports whether the server is in online mode (added in 26.2).
	OnlineMode         ns.Boolean
	EnforcesSecureChat ns.Boolean
}

func (p *S2CLogin) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.IsHardcore, err = buf.ReadBool(); err != nil {
		return err
	}
	if err = p.DimensionNames.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.Identifier, error) {
		return b.ReadIdentifier()
	}); err != nil {
		return err
	}
	if p.MaxPlayers, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ViewDistance, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SimulationDistance, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.ReducedDebugInfo, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.EnableRespawnScreen, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.DoLimitedCrafting, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.DimensionType, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.DimensionName, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.GameMode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.PreviousGameMode, err = readPreviousGameMode(buf); err != nil {
		return err
	}
	if p.IsFlat, err = buf.ReadBool(); err != nil {
		return err
	}
	if err = p.DeathLocation.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.GlobalPos, error) {
		return b.ReadGlobalPos()
	}); err != nil {
		return err
	}
	if p.PortalCooldown, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SeaLevel, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.OnlineMode, err = buf.ReadBool(); err != nil {
		return err
	}
	p.EnforcesSecureChat, err = buf.ReadBool()
	return err
}

func (p *S2CLogin) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteBool(p.IsHardcore); err != nil {
		return err
	}
	if err := p.DimensionNames.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.Identifier) error {
		return b.WriteIdentifier(v)
	}); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.MaxPlayers); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.ViewDistance); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SimulationDistance); err != nil {
		return err
	}
	if err := buf.WriteBool(p.ReducedDebugInfo); err != nil {
		return err
	}
	if err := buf.WriteBool(p.EnableRespawnScreen); err != nil {
		return err
	}
	if err := buf.WriteBool(p.DoLimitedCrafting); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.DimensionType); err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.DimensionName); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.GameMode); err != nil {
		return err
	}
	if err := writePreviousGameMode(buf, p.PreviousGameMode); err != nil {
		return err
	}
	if err := buf.WriteBool(p.IsFlat); err != nil {
		return err
	}
	if err := p.DeathLocation.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.GlobalPos) error {
		return b.WriteGlobalPos(v)
	}); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.PortalCooldown); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SeaLevel); err != nil {
		return err
	}
	if err := buf.WriteBool(p.OnlineMode); err != nil {
		return err
	}
	return buf.WriteBool(p.EnforcesSecureChat)
}

// S2CMapItemData represents "Map Data".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Map_Data
type S2CMapItemData struct {
	MapID       ns.VarInt
	Scale       ns.Int8
	Locked      ns.Boolean
	Decorations *[]MapDecoration
	ColorPatch  *MapPatch
}

// MapDecoration is one icon rendered on a map.
type MapDecoration struct {
	Type     ns.VarInt
	X        ns.Int8
	Y        ns.Int8
	Rotation ns.Int8
	Name     *ns.TextComponent
}

// MapPatch is a rectangular map-color update.
type MapPatch struct {
	Width  uint8
	Height uint8
	StartX uint8
	StartY uint8
	Colors ns.ByteArray
}

func (p *S2CMapItemData) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.MapID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Scale, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Locked, err = buf.ReadBool(); err != nil {
		return err
	}
	hasDecorations, err := buf.ReadBool()
	if err != nil {
		return err
	}
	if hasDecorations {
		count, err := buf.ReadVarInt()
		if err != nil {
			return err
		}
		if count < 0 || count > 1024 {
			return fmt.Errorf("map decoration count %d out of range", count)
		}
		decorations := make([]MapDecoration, count)
		for i := range decorations {
			if err := decorations[i].read(buf); err != nil {
				return fmt.Errorf("map decoration %d: %w", i, err)
			}
		}
		p.Decorations = &decorations
	} else {
		p.Decorations = nil
	}
	width, err := buf.ReadByte()
	if err != nil {
		return err
	}
	if width == 0 {
		p.ColorPatch = nil
		return nil
	}
	patch := &MapPatch{Width: width}
	if patch.Height, err = buf.ReadByte(); err != nil {
		return err
	}
	if patch.StartX, err = buf.ReadByte(); err != nil {
		return err
	}
	if patch.StartY, err = buf.ReadByte(); err != nil {
		return err
	}
	if patch.Colors, err = buf.ReadByteArray(16384); err != nil {
		return err
	}
	if len(patch.Colors) != int(patch.Width)*int(patch.Height) {
		return fmt.Errorf("map patch contains %d colors for %dx%d area", len(patch.Colors), patch.Width, patch.Height)
	}
	p.ColorPatch = patch
	return nil
}

func (p *S2CMapItemData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.MapID); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Scale); err != nil {
		return err
	}
	if err := buf.WriteBool(p.Locked); err != nil {
		return err
	}
	if err := buf.WriteBool(p.Decorations != nil); err != nil {
		return err
	}
	if p.Decorations != nil {
		if len(*p.Decorations) > 1024 {
			return fmt.Errorf("map decoration count %d out of range", len(*p.Decorations))
		}
		if err := buf.WriteVarInt(ns.VarInt(len(*p.Decorations))); err != nil {
			return err
		}
		for i := range *p.Decorations {
			if err := (*p.Decorations)[i].write(buf); err != nil {
				return fmt.Errorf("map decoration %d: %w", i, err)
			}
		}
	}
	if p.ColorPatch == nil {
		return buf.WriteByte(0)
	}
	patch := p.ColorPatch
	if patch.Width == 0 || patch.Height == 0 || len(patch.Colors) != int(patch.Width)*int(patch.Height) {
		return fmt.Errorf("invalid map patch %dx%d with %d colors", patch.Width, patch.Height, len(patch.Colors))
	}
	if err := buf.WriteByte(patch.Width); err != nil {
		return err
	}
	if err := buf.WriteByte(patch.Height); err != nil {
		return err
	}
	if err := buf.WriteByte(patch.StartX); err != nil {
		return err
	}
	if err := buf.WriteByte(patch.StartY); err != nil {
		return err
	}
	return buf.WriteByteArray(patch.Colors)
}

func (d *MapDecoration) read(buf *ns.PacketBuffer) error {
	var err error
	if d.Type, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if d.X, err = buf.ReadInt8(); err != nil {
		return err
	}
	if d.Y, err = buf.ReadInt8(); err != nil {
		return err
	}
	if d.Rotation, err = buf.ReadInt8(); err != nil {
		return err
	}
	hasName, err := buf.ReadBool()
	if err != nil {
		return err
	}
	if !hasName {
		d.Name = nil
		return nil
	}
	name, err := buf.ReadTextComponent()
	if err != nil {
		return err
	}
	d.Name = &name
	return nil
}

func (d *MapDecoration) write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(d.Type); err != nil {
		return err
	}
	if err := buf.WriteInt8(d.X); err != nil {
		return err
	}
	if err := buf.WriteInt8(d.Y); err != nil {
		return err
	}
	if err := buf.WriteInt8(d.Rotation); err != nil {
		return err
	}
	if err := buf.WriteBool(d.Name != nil); err != nil {
		return err
	}
	if d.Name == nil {
		return nil
	}
	return buf.WriteTextComponent(*d.Name)
}

// S2CMerchantOffers represents "Merchant Offers".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Merchant_Offers
type S2CMerchantOffers struct {
	WindowID ns.VarInt
	Data     ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CMerchantOffers) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *S2CMerchantOffers) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

// S2CMoveEntityPos represents "Update Entity Position".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Entity_Position
type S2CMoveEntityPos struct {
	EntityID ns.VarInt
	Delta    VecDelta
	OnGround ns.Boolean
}

func (p *S2CMoveEntityPos) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Delta, p.OnGround, err = readVecDelta(buf)
	return err
}

func (p *S2CMoveEntityPos) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return writeVecDelta(buf, p.Delta, p.OnGround)
}

// S2CMoveEntityPosRot represents "Update Entity Position and Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Entity_Position_And_Rotation
type S2CMoveEntityPosRot struct {
	EntityID ns.VarInt
	Delta    VecDelta
	Yaw      ns.Angle
	Pitch    ns.Angle
	OnGround ns.Boolean
}

func (p *S2CMoveEntityPosRot) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Delta, p.OnGround, err = readVecDelta(buf); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadAngle(); err != nil {
		return err
	}
	p.Pitch, err = buf.ReadAngle()
	return err
}

func (p *S2CMoveEntityPosRot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := writeVecDelta(buf, p.Delta, p.OnGround); err != nil {
		return err
	}
	if err := buf.WriteAngle(p.Yaw); err != nil {
		return err
	}
	return buf.WriteAngle(p.Pitch)
}

// S2CMoveMinecartAlongTrack represents "Move Minecart Along Track".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Move_Minecart_Along_Track
type S2CMoveMinecartAlongTrack struct {
	EntityID ns.VarInt
	Data     ns.ByteArray // rest of the packet body, undecoded
}

func (p *S2CMoveMinecartAlongTrack) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Data, err = buf.ReadRemaining()
	return err
}

func (p *S2CMoveMinecartAlongTrack) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteFixedByteArray(p.Data)
}

// S2CMoveEntityRot represents "Update Entity Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Entity_Rotation
type S2CMoveEntityRot struct {
	EntityID ns.VarInt
	Yaw      ns.Angle
	Pitch    ns.Angle
	OnGround ns.Boolean
}

func (p *S2CMoveEntityRot) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.OnGround, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadAngle(); err != nil {
		return err
	}
	p.Pitch, err = buf.ReadAngle()
	return err
}

func (p *S2CMoveEntityRot) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteBool(p.OnGround); err != nil {
		return err
	}
	if err := buf.WriteAngle(p.Yaw); err != nil {
		return err
	}
	return buf.WriteAngle(p.Pitch)
}

// S2CMoveVehicle represents "Move Vehicle (clientbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Move_Vehicle_(Clientbound)
type S2CMoveVehicle struct {
	X     ns.Float64
	Y     ns.Float64
	Z     ns.Float64
	Yaw   ns.Float32
	Pitch ns.Float32
}

func (p *S2CMoveVehicle) Read(buf *ns.PacketBuffer) error {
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
	p.Pitch, err = buf.ReadFloat32()
	return err
}

func (p *S2CMoveVehicle) Write(buf *ns.PacketBuffer) error {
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

// S2COpenBook represents "Open Book".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Open_Book
type S2COpenBook struct {
	Hand ns.VarInt
}

func (p *S2COpenBook) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Hand, err = buf.ReadVarInt()
	return err
}

func (p *S2COpenBook) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.Hand)
}

// S2COpenScreen represents "Open Screen".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Open_Screen
type S2COpenScreen struct {
	WindowID    ns.VarInt
	WindowType  ns.VarInt
	WindowTitle ns.TextComponent
}

func (p *S2COpenScreen) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.WindowType, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.WindowTitle, err = buf.ReadTextComponent()
	return err
}

func (p *S2COpenScreen) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.WindowType); err != nil {
		return err
	}
	return buf.WriteTextComponent(p.WindowTitle)
}

// S2COpenSignEditor represents "Open Sign Editor".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Open_Sign_Editor
type S2COpenSignEditor struct {
	Location ns.Position
	Slot     ns.VarInt
}

func (p *S2COpenSignEditor) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	p.Slot, err = buf.ReadVarInt()
	return err
}

func (p *S2COpenSignEditor) Write(buf *ns.PacketBuffer) error {
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	return buf.WriteVarInt(p.Slot)
}

// S2CPingPlay represents "Ping (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Ping_(Play)
type S2CPingPlay struct {
	PingID ns.Int32
}

func (p *S2CPingPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.PingID, err = buf.ReadInt32()
	return err
}

func (p *S2CPingPlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt32(p.PingID)
}

// S2CPongResponsePlay represents "Ping Response (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Ping_Response_(Play)
type S2CPongResponsePlay struct {
	Payload ns.Int64
}

func (p *S2CPongResponsePlay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Payload, err = buf.ReadInt64()
	return err
}

func (p *S2CPongResponsePlay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteInt64(p.Payload)
}

// S2CPlaceGhostRecipe represents "Place Ghost Recipe".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Place_Ghost_Recipe
type S2CPlaceGhostRecipe struct {
	WindowID      ns.VarInt
	RecipeDisplay RecipeDisplay
}

func (p *S2CPlaceGhostRecipe) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WindowID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.RecipeDisplay.read(buf)
}

func (p *S2CPlaceGhostRecipe) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.WindowID); err != nil {
		return err
	}
	return p.RecipeDisplay.write(buf)
}

// S2CPlayerAbilities represents "Player Abilities (clientbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Abilities_(Clientbound)
type S2CPlayerAbilities struct {
	Flags               ns.Int8
	FlyingSpeed         ns.Float32
	FieldOfViewModifier ns.Float32
}

func (p *S2CPlayerAbilities) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Flags, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.FlyingSpeed, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.FieldOfViewModifier, err = buf.ReadFloat32()
	return err
}

func (p *S2CPlayerAbilities) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt8(p.Flags); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.FlyingSpeed); err != nil {
		return err
	}
	return buf.WriteFloat32(p.FieldOfViewModifier)
}

// S2CPlayerChat represents "Player Chat Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Chat_Message
type S2CPlayerChat struct {
	GlobalIndex     ns.VarInt
	Sender          ns.UUID
	Index           ns.VarInt
	Signature       ns.PrefixedOptional[MessageSignature]
	Body            SignedMessageBody
	UnsignedContent ns.PrefixedOptional[ns.TextComponent]
	FilterMask      FilterMask
	ChatType        ChatTypeBound
}

// MessageSignature is a 256-byte cryptographic signature for chat messages.
type MessageSignature [256]byte

// SignedMessageBody contains the signed content of a chat message.
type SignedMessageBody struct {
	Content   ns.String
	Timestamp ns.Int64 // epoch milliseconds
	Salt      ns.Int64
	LastSeen  LastSeenMessagesPacked
}

// LastSeenMessagesPacked contains references to previously seen messages.
type LastSeenMessagesPacked struct {
	Entries ns.PrefixedArray[MessageSignaturePacked]
}

// MessageSignaturePacked is either a cache index or a full signature.
type MessageSignaturePacked struct {
	ID            ns.VarInt         // id + 1; if 0, FullSignature follows
	FullSignature *MessageSignature // only present if ID == 0
}

// FilterMask indicates how a message should be filtered.
type FilterMask struct {
	Type FilterMaskType
	Mask *ns.BitSet // only present if Type == FilterMaskPartiallyFiltered
}

// FilterMaskType indicates the type of filter mask.
type FilterMaskType ns.VarInt

const (
	FilterMaskPassThrough FilterMaskType = iota
	FilterMaskFullyFiltered
	FilterMaskPartiallyFiltered
)

// ChatTypeBound contains the chat type and sender information.
type ChatTypeBound struct {
	// Registry ID. In vanilla: 1 = normal chat, 3 = whisper, 5 = /say, 2 = /me, ...
	// TODO: accumulate the registry data in client store and reference in higher level funcs
	ChatType   ns.VarInt
	Name       ns.TextComponent                      // sender's display name
	TargetName ns.PrefixedOptional[ns.TextComponent] // target's display name (for whispers)
}

func (c *ChatTypeBound) read(buf *ns.PacketBuffer) error {
	var err error
	if c.ChatType, err = buf.ReadVarInt(); err != nil {
		return err
	}
	c.ChatType-- // Registry references use id + 1 on the wire.
	if c.Name, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	return c.TargetName.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
		return b.ReadTextComponent()
	})
}

func (c *ChatTypeBound) write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(c.ChatType + 1); err != nil {
		return err
	}
	if err := buf.WriteTextComponent(c.Name); err != nil {
		return err
	}
	return c.TargetName.EncodeWith(buf, func(b *ns.PacketBuffer, value ns.TextComponent) error {
		return b.WriteTextComponent(value)
	})
}

func (p *S2CPlayerChat) Read(buf *ns.PacketBuffer) error {
	var err error

	if p.GlobalIndex, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Sender, err = buf.ReadUUID(); err != nil {
		return err
	}
	if p.Index, err = buf.ReadVarInt(); err != nil {
		return err
	}

	// Signature (optional)
	if err = p.Signature.DecodeWith(buf, func(b *ns.PacketBuffer) (MessageSignature, error) {
		var sig MessageSignature
		data, err := b.ReadFixedByteArray(256)
		if err != nil {
			return sig, err
		}
		copy(sig[:], data)
		return sig, nil
	}); err != nil {
		return err
	}

	// Body
	if p.Body.Content, err = buf.ReadString(256); err != nil {
		return err
	}
	if p.Body.Timestamp, err = buf.ReadInt64(); err != nil {
		return err
	}
	if p.Body.Salt, err = buf.ReadInt64(); err != nil {
		return err
	}

	// LastSeen
	if err = p.Body.LastSeen.Entries.DecodeWith(buf, func(b *ns.PacketBuffer) (MessageSignaturePacked, error) {
		var msp MessageSignaturePacked
		id, err := b.ReadVarInt()
		if err != nil {
			return msp, err
		}
		msp.ID = id
		if id == 0 {
			var sig MessageSignature
			data, err := b.ReadFixedByteArray(256)
			if err != nil {
				return msp, err
			}
			copy(sig[:], data)
			msp.FullSignature = &sig
		}
		return msp, nil
	}); err != nil {
		return err
	}

	// UnsignedContent (optional)
	if err = p.UnsignedContent.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
		return b.ReadTextComponent()
	}); err != nil {
		return err
	}

	// FilterMask
	filterType, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	p.FilterMask.Type = FilterMaskType(filterType)
	if p.FilterMask.Type == FilterMaskPartiallyFiltered {
		bitset := &ns.BitSet{}
		if err = bitset.Decode(buf); err != nil {
			return err
		}
		p.FilterMask.Mask = bitset
	}

	return p.ChatType.read(buf)
}

func (p *S2CPlayerChat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.GlobalIndex); err != nil {
		return err
	}
	if err := buf.WriteUUID(p.Sender); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Index); err != nil {
		return err
	}

	// Signature
	if err := p.Signature.EncodeWith(buf, func(b *ns.PacketBuffer, sig MessageSignature) error {
		return b.WriteFixedByteArray(sig[:])
	}); err != nil {
		return err
	}

	// Body
	if err := buf.WriteString(p.Body.Content); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Body.Timestamp); err != nil {
		return err
	}
	if err := buf.WriteInt64(p.Body.Salt); err != nil {
		return err
	}

	// LastSeen
	if err := p.Body.LastSeen.Entries.EncodeWith(buf, func(b *ns.PacketBuffer, msp MessageSignaturePacked) error {
		if err := b.WriteVarInt(msp.ID); err != nil {
			return err
		}
		if msp.ID != 0 {
			return nil
		}
		if msp.FullSignature == nil {
			return errors.New("last-seen entry with ID 0 requires a full signature")
		}
		return b.WriteFixedByteArray(msp.FullSignature[:])
	}); err != nil {
		return err
	}

	// UnsignedContent
	if err := p.UnsignedContent.EncodeWith(buf, func(b *ns.PacketBuffer, tc ns.TextComponent) error {
		return b.WriteTextComponent(tc)
	}); err != nil {
		return err
	}

	// FilterMask
	if err := buf.WriteVarInt(ns.VarInt(p.FilterMask.Type)); err != nil {
		return err
	}
	if p.FilterMask.Type == FilterMaskPartiallyFiltered {
		if p.FilterMask.Mask == nil {
			return errors.New("partially filtered message requires a filter mask")
		}
		if err := p.FilterMask.Mask.Encode(buf); err != nil {
			return err
		}
	}

	return p.ChatType.write(buf)
}

// S2CPlayerCombatEnd represents "End Combat".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#End_Combat
type S2CPlayerCombatEnd struct {
	Duration ns.VarInt
}

func (p *S2CPlayerCombatEnd) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Duration, err = buf.ReadVarInt()
	return err
}

func (p *S2CPlayerCombatEnd) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.Duration)
}

// S2CPlayerCombatEnter represents "Enter Combat".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Enter_Combat
type S2CPlayerCombatEnter struct{}

func (p *S2CPlayerCombatEnter) Read(*ns.PacketBuffer) error  { return nil }
func (p *S2CPlayerCombatEnter) Write(*ns.PacketBuffer) error { return nil }

// S2CPlayerCombatKill represents "Combat Death".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Combat_Death
type S2CPlayerCombatKill struct {
	PlayerID ns.VarInt
	Message  ns.TextComponent
}

func (p *S2CPlayerCombatKill) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.PlayerID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Message, err = buf.ReadTextComponent()
	return err
}

func (p *S2CPlayerCombatKill) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.PlayerID); err != nil {
		return err
	}
	return buf.WriteTextComponent(p.Message)
}

// S2CPlayerInfoRemove represents "Player Info Remove".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Info_Remove
type S2CPlayerInfoRemove struct {
	UUIDs []ns.UUID
}

func (p *S2CPlayerInfoRemove) Read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "player UUID", maxListCount)
	if err != nil {
		return err
	}
	p.UUIDs = make([]ns.UUID, count)
	for i := range p.UUIDs {
		if p.UUIDs[i], err = buf.ReadUUID(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CPlayerInfoRemove) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.UUIDs))); err != nil {
		return err
	}
	for _, id := range p.UUIDs {
		if err := buf.WriteUUID(id); err != nil {
			return err
		}
	}
	return nil
}

// S2CPlayerInfoUpdate represents "Player Info Update".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Info_Update
type S2CPlayerInfoUpdate struct {
	Actions PlayerInfoActions
	Entries []PlayerInfoEntry
}

func (p *S2CPlayerInfoUpdate) Read(buf *ns.PacketBuffer) error {
	return p.read(buf)
}

func (p *S2CPlayerInfoUpdate) Write(buf *ns.PacketBuffer) error {
	return p.write(buf)
}

// S2CPlayerLookAt represents "Look At".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Look_At
type S2CPlayerLookAt struct {
	FeetEyes       ns.VarInt
	TargetX        ns.Float64
	TargetY        ns.Float64
	TargetZ        ns.Float64
	IsEntity       ns.Boolean
	EntityID       ns.VarInt
	EntityFeetEyes ns.VarInt
}

func (p *S2CPlayerLookAt) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.FeetEyes, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.TargetX, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.TargetY, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.TargetZ, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.IsEntity, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.IsEntity {
		if p.EntityID, err = buf.ReadVarInt(); err != nil {
			return err
		}
		p.EntityFeetEyes, err = buf.ReadVarInt()
	}
	return err
}

func (p *S2CPlayerLookAt) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.FeetEyes); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.TargetX); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.TargetY); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.TargetZ); err != nil {
		return err
	}
	if err := buf.WriteBool(p.IsEntity); err != nil {
		return err
	}
	if p.IsEntity {
		if err := buf.WriteVarInt(p.EntityID); err != nil {
			return err
		}
		return buf.WriteVarInt(p.EntityFeetEyes)
	}
	return nil
}

// S2CPlayerPosition represents "Synchronize Player Position".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Synchronize_Player_Position
type S2CPlayerPosition struct {
	TeleportID ns.VarInt
	X          ns.Float64
	Y          ns.Float64
	Z          ns.Float64
	VelocityX  ns.Float64
	VelocityY  ns.Float64
	VelocityZ  ns.Float64
	Yaw        ns.Float32
	Pitch      ns.Float32
	Flags      ns.Int32
}

func (p *S2CPlayerPosition) Read(buf *ns.PacketBuffer) error {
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
	if p.VelocityX, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.VelocityY, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.VelocityZ, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt32()
	return err
}

func (p *S2CPlayerPosition) Write(buf *ns.PacketBuffer) error {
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
	if err := buf.WriteFloat64(p.VelocityX); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.VelocityY); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.VelocityZ); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteInt32(p.Flags)
}

// S2CPlayerRotation represents "Player Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Player_Rotation
type S2CPlayerRotation struct {
	Yaw           ns.Float32
	RelativeYaw   ns.Boolean
	Pitch         ns.Float32
	RelativePitch ns.Boolean
}

func (p *S2CPlayerRotation) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.RelativeYaw, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.RelativePitch, err = buf.ReadBool()
	return err
}

func (p *S2CPlayerRotation) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteBool(p.RelativeYaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteBool(p.RelativePitch)
}

// S2CRecipeBookAdd represents "Recipe Book Add".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Recipe_Book_Add
type S2CRecipeBookAdd struct {
	Entries []RecipeBookEntry
	Replace ns.Boolean
}

func (p *S2CRecipeBookAdd) Read(buf *ns.PacketBuffer) error {
	entryCount, err := readCount(buf, "recipe book entry", maxListCount)
	if err != nil {
		return err
	}
	p.Entries = make([]RecipeBookEntry, entryCount)
	for i := range p.Entries {
		if err := p.Entries[i].read(buf); err != nil {
			return err
		}
	}
	p.Replace, err = buf.ReadBool()
	return err
}

func (p *S2CRecipeBookAdd) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Entries))); err != nil {
		return err
	}
	for _, entry := range p.Entries {
		if err := entry.write(buf); err != nil {
			return err
		}
	}
	return buf.WriteBool(p.Replace)
}

// S2CRecipeBookRemove represents "Recipe Book Remove".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Recipe_Book_Remove
type S2CRecipeBookRemove struct {
	Recipes []ns.VarInt
}

func (p *S2CRecipeBookRemove) Read(buf *ns.PacketBuffer) error {
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 65536 {
		return fmt.Errorf("invalid recipe display id count %d", count)
	}
	p.Recipes = make([]ns.VarInt, count)
	for i := range p.Recipes {
		if p.Recipes[i], err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CRecipeBookRemove) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Recipes))); err != nil {
		return err
	}
	for _, recipe := range p.Recipes {
		if err := buf.WriteVarInt(recipe); err != nil {
			return err
		}
	}
	return nil
}

// S2CRecipeBookSettings represents "Recipe Book Settings".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Recipe_Book_Settings
type S2CRecipeBookSettings struct {
	CraftingRecipeBookOpen             ns.Boolean
	CraftingRecipeBookFilterActive     ns.Boolean
	SmeltingRecipeBookOpen             ns.Boolean
	SmeltingRecipeBookFilterActive     ns.Boolean
	BlastFurnaceRecipeBookOpen         ns.Boolean
	BlastFurnaceRecipeBookFilterActive ns.Boolean
	SmokerRecipeBookOpen               ns.Boolean
	SmokerRecipeBookFilterActive       ns.Boolean
}

func (p *S2CRecipeBookSettings) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.CraftingRecipeBookOpen, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.CraftingRecipeBookFilterActive, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.SmeltingRecipeBookOpen, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.SmeltingRecipeBookFilterActive, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.BlastFurnaceRecipeBookOpen, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.BlastFurnaceRecipeBookFilterActive, err = buf.ReadBool(); err != nil {
		return err
	}
	if p.SmokerRecipeBookOpen, err = buf.ReadBool(); err != nil {
		return err
	}
	p.SmokerRecipeBookFilterActive, err = buf.ReadBool()
	return err
}

func (p *S2CRecipeBookSettings) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteBool(p.CraftingRecipeBookOpen); err != nil {
		return err
	}
	if err := buf.WriteBool(p.CraftingRecipeBookFilterActive); err != nil {
		return err
	}
	if err := buf.WriteBool(p.SmeltingRecipeBookOpen); err != nil {
		return err
	}
	if err := buf.WriteBool(p.SmeltingRecipeBookFilterActive); err != nil {
		return err
	}
	if err := buf.WriteBool(p.BlastFurnaceRecipeBookOpen); err != nil {
		return err
	}
	if err := buf.WriteBool(p.BlastFurnaceRecipeBookFilterActive); err != nil {
		return err
	}
	if err := buf.WriteBool(p.SmokerRecipeBookOpen); err != nil {
		return err
	}
	return buf.WriteBool(p.SmokerRecipeBookFilterActive)
}

// S2CRemoveEntities represents "Remove Entities".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Remove_Entities
type S2CRemoveEntities struct {
	EntityIds []ns.VarInt
}

func (p *S2CRemoveEntities) Read(buf *ns.PacketBuffer) error {
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 65536 {
		return fmt.Errorf("invalid removed entity count %d", count)
	}
	p.EntityIds = make([]ns.VarInt, count)
	for i := range p.EntityIds {
		if p.EntityIds[i], err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CRemoveEntities) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.EntityIds))); err != nil {
		return err
	}
	for _, entityID := range p.EntityIds {
		if err := buf.WriteVarInt(entityID); err != nil {
			return err
		}
	}
	return nil
}

// S2CRemoveMobEffect represents "Remove Entity Effect".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Remove_Entity_Effect
type S2CRemoveMobEffect struct {
	EntityID ns.VarInt
	EffectID ns.VarInt
}

func (p *S2CRemoveMobEffect) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.EffectID, err = buf.ReadVarInt()
	return err
}

func (p *S2CRemoveMobEffect) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.EffectID)
}

// S2CResetScore represents "Reset Score".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Reset_Score
type S2CResetScore struct {
	EntityName    ns.String
	ObjectiveName ns.PrefixedOptional[ns.String]
}

func (p *S2CResetScore) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityName, err = buf.ReadString(32767); err != nil {
		return err
	}
	return p.ObjectiveName.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.String, error) {
		return b.ReadString(32767)
	})
}

func (p *S2CResetScore) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.EntityName); err != nil {
		return err
	}
	return p.ObjectiveName.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.String) error {
		return b.WriteString(v)
	})
}

// S2CResourcePackPopPlay represents "Remove Resource Pack (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Remove_Resource_Pack_(Play)
type S2CResourcePackPopPlay struct {
	UUID ns.PrefixedOptional[ns.UUID]
}

func (p *S2CResourcePackPopPlay) Read(buf *ns.PacketBuffer) error {
	return p.UUID.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.UUID, error) {
		return b.ReadUUID()
	})
}

func (p *S2CResourcePackPopPlay) Write(buf *ns.PacketBuffer) error {
	return p.UUID.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.UUID) error {
		return b.WriteUUID(v)
	})
}

// S2CResourcePackPushPlay represents "Add Resource Pack (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Add_Resource_Pack_(Play)
type S2CResourcePackPushPlay struct {
	UUID          ns.UUID
	URL           ns.String
	Hash          ns.String
	Forced        ns.Boolean
	PromptMessage ns.PrefixedOptional[ns.TextComponent]
}

func (p *S2CResourcePackPushPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.UUID, err = buf.ReadUUID(); err != nil {
		return err
	}
	if p.URL, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Hash, err = buf.ReadString(40); err != nil {
		return err
	}
	if p.Forced, err = buf.ReadBool(); err != nil {
		return err
	}
	return p.PromptMessage.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
		return b.ReadTextComponent()
	})
}

func (p *S2CResourcePackPushPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteUUID(p.UUID); err != nil {
		return err
	}
	if err := buf.WriteString(p.URL); err != nil {
		return err
	}
	if err := buf.WriteString(p.Hash); err != nil {
		return err
	}
	if err := buf.WriteBool(p.Forced); err != nil {
		return err
	}
	return p.PromptMessage.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.TextComponent) error {
		return b.WriteTextComponent(v)
	})
}

// S2CRespawn represents "Respawn".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Respawn
type S2CRespawn struct {
	DimensionType    ns.VarInt
	DimensionName    ns.Identifier
	GameMode         ns.VarInt
	PreviousGameMode ns.VarInt // -1 means absent; encoded as OPTIONAL_VAR_INT.
	IsFlat           ns.Boolean
	DeathLocation    ns.PrefixedOptional[ns.GlobalPos]
	PortalCooldown   ns.VarInt
	SeaLevel         ns.VarInt
	DataKept         ns.Int8
}

func (p *S2CRespawn) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.DimensionType, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.DimensionName, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.GameMode, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.PreviousGameMode, err = readPreviousGameMode(buf); err != nil {
		return err
	}
	if p.IsFlat, err = buf.ReadBool(); err != nil {
		return err
	}
	if err = p.DeathLocation.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.GlobalPos, error) {
		return b.ReadGlobalPos()
	}); err != nil {
		return err
	}
	if p.PortalCooldown, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.SeaLevel, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.DataKept, err = buf.ReadInt8()
	return err
}

func (p *S2CRespawn) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.DimensionType); err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.DimensionName); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.GameMode); err != nil {
		return err
	}
	if err := writePreviousGameMode(buf, p.PreviousGameMode); err != nil {
		return err
	}
	if err := buf.WriteBool(p.IsFlat); err != nil {
		return err
	}
	if err := p.DeathLocation.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.GlobalPos) error {
		return b.WriteGlobalPos(v)
	}); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.PortalCooldown); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SeaLevel); err != nil {
		return err
	}
	return buf.WriteInt8(p.DataKept)
}

// S2CRotateHead represents "Set Head Rotation".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Head_Rotation
type S2CRotateHead struct {
	EntityID ns.VarInt
	HeadYaw  ns.Angle
}

func (p *S2CRotateHead) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.HeadYaw, err = buf.ReadAngle()
	return err
}

func (p *S2CRotateHead) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteAngle(p.HeadYaw)
}

// S2CSectionBlocksUpdate represents "Update Section Blocks".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Section_Blocks
type S2CSectionBlocksUpdate struct {
	ChunkSectionPosition ns.Int64
	Blocks               ns.PrefixedArray[ns.VarLong]
}

func (p *S2CSectionBlocksUpdate) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkSectionPosition, err = buf.ReadInt64(); err != nil {
		return err
	}
	return p.Blocks.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.VarLong, error) {
		return b.ReadVarLong()
	})
}

func (p *S2CSectionBlocksUpdate) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt64(p.ChunkSectionPosition); err != nil {
		return err
	}
	return p.Blocks.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.VarLong) error {
		return b.WriteVarLong(v)
	})
}

// S2CSelectAdvancementsTab represents "Select Advancements Tab".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Select_Advancements_Tab
type S2CSelectAdvancementsTab struct {
	Identifier ns.PrefixedOptional[ns.Identifier]
}

func (p *S2CSelectAdvancementsTab) Read(buf *ns.PacketBuffer) error {
	return p.Identifier.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.Identifier, error) {
		return b.ReadIdentifier()
	})
}

func (p *S2CSelectAdvancementsTab) Write(buf *ns.PacketBuffer) error {
	return p.Identifier.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.Identifier) error {
		return b.WriteIdentifier(v)
	})
}

// S2CServerData represents "Server Data".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Server_Data
type S2CServerData struct {
	Motd ns.TextComponent
	Icon ns.PrefixedOptional[ns.ByteArray]
}

func (p *S2CServerData) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Motd, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	return p.Icon.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.ByteArray, error) {
		return b.ReadByteArray(1048576)
	})
}

func (p *S2CServerData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.Motd); err != nil {
		return err
	}
	return p.Icon.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.ByteArray) error {
		return b.WriteByteArray(v)
	})
}

// S2CSetActionBarText represents "Set Action Bar Text".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Action_Bar_Text
type S2CSetActionBarText struct {
	Text ns.TextComponent
}

func (p *S2CSetActionBarText) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Text, err = buf.ReadTextComponent()
	return err
}

func (p *S2CSetActionBarText) Write(buf *ns.PacketBuffer) error {
	return buf.WriteTextComponent(p.Text)
}

// S2CSetBorderCenter represents "Set Border Center".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Border_Center
type S2CSetBorderCenter struct {
	X ns.Float64
	Z ns.Float64
}

func (p *S2CSetBorderCenter) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.X, err = buf.ReadFloat64(); err != nil {
		return err
	}
	p.Z, err = buf.ReadFloat64()
	return err
}

func (p *S2CSetBorderCenter) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.X); err != nil {
		return err
	}
	return buf.WriteFloat64(p.Z)
}

// S2CSetBorderLerpSize represents "Set Border Lerp Size".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Border_Lerp_Size
type S2CSetBorderLerpSize struct {
	OldDiameter ns.Float64
	NewDiameter ns.Float64
	Speed       ns.VarLong
}

func (p *S2CSetBorderLerpSize) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.OldDiameter, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.NewDiameter, err = buf.ReadFloat64(); err != nil {
		return err
	}
	p.Speed, err = buf.ReadVarLong()
	return err
}

func (p *S2CSetBorderLerpSize) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat64(p.OldDiameter); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.NewDiameter); err != nil {
		return err
	}
	return buf.WriteVarLong(p.Speed)
}

// S2CSetBorderSize represents "Set Border Size".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Border_Size
type S2CSetBorderSize struct {
	Diameter ns.Float64
}

func (p *S2CSetBorderSize) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Diameter, err = buf.ReadFloat64()
	return err
}

func (p *S2CSetBorderSize) Write(buf *ns.PacketBuffer) error {
	return buf.WriteFloat64(p.Diameter)
}

// S2CSetBorderWarningDelay represents "Set Border Warning Delay".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Border_Warning_Delay
type S2CSetBorderWarningDelay struct {
	WarningTime ns.VarInt
}

func (p *S2CSetBorderWarningDelay) Read(buf *ns.PacketBuffer) error {
	var err error
	p.WarningTime, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetBorderWarningDelay) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.WarningTime)
}

// S2CSetBorderWarningDistance represents "Set Border Warning Distance".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Border_Warning_Distance
type S2CSetBorderWarningDistance struct {
	WarningBlocks ns.VarInt
}

func (p *S2CSetBorderWarningDistance) Read(buf *ns.PacketBuffer) error {
	var err error
	p.WarningBlocks, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetBorderWarningDistance) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.WarningBlocks)
}

// S2CSetCamera represents "Set Camera".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Camera
type S2CSetCamera struct {
	CameraID ns.VarInt
}

func (p *S2CSetCamera) Read(buf *ns.PacketBuffer) error {
	var err error
	p.CameraID, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetCamera) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.CameraID)
}

// S2CSetChunkCacheCenter represents "Set Center Chunk".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Center_Chunk
type S2CSetChunkCacheCenter struct {
	ChunkX ns.VarInt
	ChunkZ ns.VarInt
}

func (p *S2CSetChunkCacheCenter) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ChunkX, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.ChunkZ, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetChunkCacheCenter) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.ChunkX); err != nil {
		return err
	}
	return buf.WriteVarInt(p.ChunkZ)
}

// S2CSetChunkCacheRadius represents "Set Render Distance".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Render_Distance
type S2CSetChunkCacheRadius struct {
	ViewDistance ns.VarInt
}

func (p *S2CSetChunkCacheRadius) Read(buf *ns.PacketBuffer) error {
	var err error
	p.ViewDistance, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetChunkCacheRadius) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.ViewDistance)
}

// S2CSetCursorItem represents "Set Cursor Item".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Cursor_Item
type S2CSetCursorItem struct {
	CarriedItem ns.Slot
}

func (p *S2CSetCursorItem) Read(buf *ns.PacketBuffer) error {
	var err error
	p.CarriedItem, err = buf.ReadSlot(items.Decoder())
	return err
}

func (p *S2CSetCursorItem) Write(buf *ns.PacketBuffer) error {
	return buf.WriteSlot(p.CarriedItem)
}

// S2CSetDefaultSpawnPosition represents "Set Default Spawn Position".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Default_Spawn_Position
type S2CSetDefaultSpawnPosition struct {
	DimensionName ns.Identifier
	Location      ns.Position
	Yaw           ns.Float32
	Pitch         ns.Float32
}

func (p *S2CSetDefaultSpawnPosition) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.DimensionName, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	if p.Location, err = buf.ReadPosition(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Pitch, err = buf.ReadFloat32()
	return err
}

func (p *S2CSetDefaultSpawnPosition) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.DimensionName); err != nil {
		return err
	}
	if err := buf.WritePosition(p.Location); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	return buf.WriteFloat32(p.Pitch)
}

// S2CSetDisplayObjective represents "Display Objective".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Display_Objective
type S2CSetDisplayObjective struct {
	Position  ns.VarInt
	ScoreName ns.String
}

func (p *S2CSetDisplayObjective) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Position, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.ScoreName, err = buf.ReadString(32767)
	return err
}

func (p *S2CSetDisplayObjective) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Position); err != nil {
		return err
	}
	return buf.WriteString(p.ScoreName)
}

// S2CSetEntityData represents "Set Entity Metadata".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Entity_Metadata
type S2CSetEntityData struct {
	EntityID ns.VarInt
	Metadata entities.Metadata
}

func (p *S2CSetEntityData) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Metadata, err = entities.ReadMetadata(buf)
	return err
}

func (p *S2CSetEntityData) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return entities.WriteMetadata(buf, p.Metadata)
}

// S2CSetEntityLink represents "Link Entities".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Link_Entities
type S2CSetEntityLink struct {
	AttachedEntityID ns.Int32
	HoldingEntityID  ns.Int32
}

func (p *S2CSetEntityLink) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.AttachedEntityID, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.HoldingEntityID, err = buf.ReadInt32()
	return err
}

func (p *S2CSetEntityLink) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.AttachedEntityID); err != nil {
		return err
	}
	return buf.WriteInt32(p.HoldingEntityID)
}

// S2CSetEntityMotion represents "Set Entity Velocity".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Entity_Velocity
type S2CSetEntityMotion struct {
	EntityID ns.VarInt
	Velocity ns.LpVec3
}

func (p *S2CSetEntityMotion) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Velocity, err = buf.ReadLpVec3()
	return err
}

func (p *S2CSetEntityMotion) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteLpVec3(p.Velocity)
}

// S2CSetEquipment represents "Set Equipment".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Equipment
type S2CSetEquipment struct {
	EntityID ns.VarInt
	Slots    []EquipmentEntry
}

// EquipmentEntry pairs an EquipmentSlot ordinal with an item stack.
type EquipmentEntry struct {
	Slot ns.Uint8
	Item ns.Slot
}

func (p *S2CSetEquipment) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Slots = nil
	for {
		rawSlot, err := buf.ReadUint8()
		if err != nil {
			return err
		}
		item, err := buf.ReadSlot(items.Decoder())
		if err != nil {
			return err
		}
		p.Slots = append(p.Slots, EquipmentEntry{Slot: rawSlot & 0x7f, Item: item})
		if rawSlot&0x80 == 0 {
			return nil
		}
		if len(p.Slots) >= 128 {
			return fmt.Errorf("too many equipment entries")
		}
	}
}

func (p *S2CSetEquipment) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if len(p.Slots) == 0 {
		return fmt.Errorf("set equipment packet has no entries")
	}
	for i, entry := range p.Slots {
		slot := entry.Slot & 0x7f
		if i != len(p.Slots)-1 {
			slot |= 0x80
		}
		if err := buf.WriteUint8(slot); err != nil {
			return err
		}
		if err := buf.WriteSlot(entry.Item); err != nil {
			return err
		}
	}
	return nil
}

// S2CSetExperience represents "Set Experience".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Experience
type S2CSetExperience struct {
	ExperienceBar   ns.Float32
	Level           ns.VarInt
	TotalExperience ns.VarInt
}

func (p *S2CSetExperience) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ExperienceBar, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Level, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.TotalExperience, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetExperience) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat32(p.ExperienceBar); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Level); err != nil {
		return err
	}
	return buf.WriteVarInt(p.TotalExperience)
}

// S2CSetHealth represents "Set Health".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Health
type S2CSetHealth struct {
	Health         ns.Float32
	Food           ns.VarInt
	FoodSaturation ns.Float32
}

func (p *S2CSetHealth) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Health, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Food, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.FoodSaturation, err = buf.ReadFloat32()
	return err
}

func (p *S2CSetHealth) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat32(p.Health); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Food); err != nil {
		return err
	}
	return buf.WriteFloat32(p.FoodSaturation)
}

// S2CSetHeldSlot represents "Set Held Item (clientbound)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Held_Item_(Clientbound)
type S2CSetHeldSlot struct {
	Slot ns.VarInt
}

func (p *S2CSetHeldSlot) Read(buf *ns.PacketBuffer) error {
	var err error
	p.Slot, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetHeldSlot) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.Slot)
}

// S2CSetObjective represents "Update Objectives".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Objectives
type S2CSetObjective struct {
	ObjectiveName ns.String
	Mode          ns.Int8 // 0 add, 1 remove, 2 change
	DisplayName   ns.TextComponent
	RenderType    ns.VarInt // 0 integer, 1 hearts
	NumberFormat  ns.PrefixedOptional[ns.NumberFormat]
}

func (p *S2CSetObjective) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.ObjectiveName, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Mode, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Mode != 0 && p.Mode != 2 {
		return nil
	}
	if p.DisplayName, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	if p.RenderType, err = buf.ReadVarInt(); err != nil {
		return err
	}
	return p.NumberFormat.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.NumberFormat, error) {
		var f ns.NumberFormat
		err := f.Decode(b)
		return f, err
	})
}

func (p *S2CSetObjective) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.ObjectiveName); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Mode); err != nil {
		return err
	}
	if p.Mode != 0 && p.Mode != 2 {
		return nil
	}
	if err := buf.WriteTextComponent(p.DisplayName); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.RenderType); err != nil {
		return err
	}
	return p.NumberFormat.EncodeWith(buf, func(b *ns.PacketBuffer, f ns.NumberFormat) error {
		return f.Encode(b)
	})
}

// S2CSetPassengers represents "Set Passengers".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Passengers
type S2CSetPassengers struct {
	EntityID   ns.VarInt
	Passengers []ns.VarInt
}

func (p *S2CSetPassengers) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 65536 {
		return fmt.Errorf("invalid passenger count %d", count)
	}
	p.Passengers = make([]ns.VarInt, count)
	for i := range p.Passengers {
		if p.Passengers[i], err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CSetPassengers) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Passengers))); err != nil {
		return err
	}
	for _, passenger := range p.Passengers {
		if err := buf.WriteVarInt(passenger); err != nil {
			return err
		}
	}
	return nil
}

// S2CSetPlayerInventory represents "Set Player Inventory Slot".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Player_Inventory_Slot
type S2CSetPlayerInventory struct {
	Slot     ns.VarInt
	SlotData ns.Slot
}

func (p *S2CSetPlayerInventory) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Slot, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.SlotData, err = buf.ReadSlot(items.Decoder())
	return err
}

func (p *S2CSetPlayerInventory) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Slot); err != nil {
		return err
	}
	return buf.WriteSlot(p.SlotData)
}

// S2CSetPlayerTeam represents "Update Teams".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Teams
// PlayerTeamParameters is present for create/change team methods. Visibility,
// collision and color are registry/enum VarInts in Minecraft 26.2.
type PlayerTeamParameters struct {
	DisplayName       ns.TextComponent
	MemberNamePrefix  ns.TextComponent
	MemberNameSuffix  ns.TextComponent
	NameTagVisibility ns.VarInt
	CollisionRule     ns.VarInt
	Color             ns.PrefixedOptional[ns.VarInt]
	Options           ns.Int8 // bit 0 friendly fire, bit 1 see invisible allies
}

func (p *PlayerTeamParameters) read(buf *ns.PacketBuffer) error {
	var err error
	if p.DisplayName, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	if p.MemberNamePrefix, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	if p.MemberNameSuffix, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	if p.NameTagVisibility, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.CollisionRule, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if err := p.Color.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.VarInt, error) { return b.ReadVarInt() }); err != nil {
		return err
	}
	p.Options, err = buf.ReadInt8()
	return err
}

func (p PlayerTeamParameters) write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.DisplayName); err != nil {
		return err
	}
	if err := buf.WriteTextComponent(p.MemberNamePrefix); err != nil {
		return err
	}
	if err := buf.WriteTextComponent(p.MemberNameSuffix); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.NameTagVisibility); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.CollisionRule); err != nil {
		return err
	}
	if err := p.Color.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.VarInt) error { return b.WriteVarInt(v) }); err != nil {
		return err
	}
	return buf.WriteInt8(p.Options)
}

type S2CSetPlayerTeam struct {
	TeamName   ns.String
	Method     ns.Int8 // 0 create, 1 remove, 2 change, 3 join, 4 leave
	Parameters *PlayerTeamParameters
	Players    ns.PrefixedArray[ns.String]
}

func (p *S2CSetPlayerTeam) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TeamName, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Method, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Method == 0 || p.Method == 2 {
		p.Parameters = &PlayerTeamParameters{}
		if err := p.Parameters.read(buf); err != nil {
			return err
		}
	}
	if p.Method == 0 || p.Method == 3 || p.Method == 4 {
		return p.Players.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.String, error) { return b.ReadString(32767) })
	}
	return nil
}

func (p *S2CSetPlayerTeam) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.TeamName); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Method); err != nil {
		return err
	}
	if p.Method == 0 || p.Method == 2 {
		if p.Parameters == nil {
			return fmt.Errorf("team method %d requires parameters", p.Method)
		}
		if err := p.Parameters.write(buf); err != nil {
			return err
		}
	}
	if p.Method == 0 || p.Method == 3 || p.Method == 4 {
		return p.Players.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.String) error { return b.WriteString(v) })
	}
	return nil
}

// S2CSetScore represents "Update Score".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Score
type S2CSetScore struct {
	EntityName    ns.String
	ObjectiveName ns.String
	Value         ns.VarInt
	DisplayName   ns.PrefixedOptional[ns.TextComponent]
	NumberFormat  ns.PrefixedOptional[ns.NumberFormat]
}

func (p *S2CSetScore) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityName, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.ObjectiveName, err = buf.ReadString(32767); err != nil {
		return err
	}
	if p.Value, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if err := p.DisplayName.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.TextComponent, error) {
		return b.ReadTextComponent()
	}); err != nil {
		return err
	}
	return p.NumberFormat.DecodeWith(buf, func(b *ns.PacketBuffer) (ns.NumberFormat, error) {
		var f ns.NumberFormat
		err := f.Decode(b)
		return f, err
	})
}

func (p *S2CSetScore) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteString(p.EntityName); err != nil {
		return err
	}
	if err := buf.WriteString(p.ObjectiveName); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Value); err != nil {
		return err
	}
	if err := p.DisplayName.EncodeWith(buf, func(b *ns.PacketBuffer, v ns.TextComponent) error {
		return b.WriteTextComponent(v)
	}); err != nil {
		return err
	}
	return p.NumberFormat.EncodeWith(buf, func(b *ns.PacketBuffer, f ns.NumberFormat) error {
		return f.Encode(b)
	})
}

// S2CSetSimulationDistance represents "Set Simulation Distance".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Simulation_Distance
type S2CSetSimulationDistance struct {
	SimulationDistance ns.VarInt
}

func (p *S2CSetSimulationDistance) Read(buf *ns.PacketBuffer) error {
	var err error
	p.SimulationDistance, err = buf.ReadVarInt()
	return err
}

func (p *S2CSetSimulationDistance) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.SimulationDistance)
}

// S2CSetSubtitleText represents "Set Subtitle Text".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Subtitle_Text
type S2CSetSubtitleText struct {
	SubtitleText ns.TextComponent
}

func (p *S2CSetSubtitleText) Read(buf *ns.PacketBuffer) error {
	var err error
	p.SubtitleText, err = buf.ReadTextComponent()
	return err
}

func (p *S2CSetSubtitleText) Write(buf *ns.PacketBuffer) error {
	return buf.WriteTextComponent(p.SubtitleText)
}

// S2CSetTime represents "Update Time".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Time
type S2CSetTime struct {
	WorldAge     ns.Int64
	ClockUpdates []ClockUpdate
}

// ClockUpdate represents a single clock state update.
// WorldClock is a VarInt holder reference into the minecraft:world_clock registry.
type ClockUpdate struct {
	WorldClock  ns.VarInt
	TotalTicks  ns.VarLong
	PartialTick ns.Float32
	Rate        ns.Float32
}

func (p *S2CSetTime) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.WorldAge, err = buf.ReadInt64(); err != nil {
		return err
	}
	count, err := readCount(buf, "clock update", maxListCount)
	if err != nil {
		return err
	}
	p.ClockUpdates = make([]ClockUpdate, count)
	for i := range p.ClockUpdates {
		if p.ClockUpdates[i].WorldClock, err = buf.ReadVarInt(); err != nil {
			return err
		}
		if p.ClockUpdates[i].TotalTicks, err = buf.ReadVarLong(); err != nil {
			return err
		}
		if p.ClockUpdates[i].PartialTick, err = buf.ReadFloat32(); err != nil {
			return err
		}
		if p.ClockUpdates[i].Rate, err = buf.ReadFloat32(); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CSetTime) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt64(p.WorldAge); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.ClockUpdates))); err != nil {
		return err
	}
	for _, cu := range p.ClockUpdates {
		if err := buf.WriteVarInt(cu.WorldClock); err != nil {
			return err
		}
		if err := buf.WriteVarLong(cu.TotalTicks); err != nil {
			return err
		}
		if err := buf.WriteFloat32(cu.PartialTick); err != nil {
			return err
		}
		if err := buf.WriteFloat32(cu.Rate); err != nil {
			return err
		}
	}
	return nil
}

// S2CSetTitleText represents "Set Title Text".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Title_Text
type S2CSetTitleText struct {
	TitleText ns.TextComponent
}

func (p *S2CSetTitleText) Read(buf *ns.PacketBuffer) error {
	var err error
	p.TitleText, err = buf.ReadTextComponent()
	return err
}

func (p *S2CSetTitleText) Write(buf *ns.PacketBuffer) error {
	return buf.WriteTextComponent(p.TitleText)
}

// S2CSetTitlesAnimation represents "Set Title Animation Times".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Title_Animation_Times
type S2CSetTitlesAnimation struct {
	FadeIn  ns.Int32
	Stay    ns.Int32
	FadeOut ns.Int32
}

func (p *S2CSetTitlesAnimation) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.FadeIn, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.Stay, err = buf.ReadInt32(); err != nil {
		return err
	}
	p.FadeOut, err = buf.ReadInt32()
	return err
}

func (p *S2CSetTitlesAnimation) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt32(p.FadeIn); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.Stay); err != nil {
		return err
	}
	return buf.WriteInt32(p.FadeOut)
}

// S2CSoundEntity represents "Entity Sound Effect".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Entity_Sound_Effect
type S2CSoundEntity struct {
	SoundEvent    ns.SoundEvent
	SoundCategory ns.VarInt
	EntityID      ns.VarInt
	Volume        ns.Float32
	Pitch         ns.Float32
	Seed          ns.Int64
}

func (p *S2CSoundEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	if err = p.SoundEvent.Decode(buf); err != nil {
		return err
	}
	if p.SoundCategory, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Volume, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Seed, err = buf.ReadInt64()
	return err
}

func (p *S2CSoundEntity) Write(buf *ns.PacketBuffer) error {
	if err := p.SoundEvent.Encode(buf); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SoundCategory); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Volume); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteInt64(p.Seed)
}

// S2CSound represents "Sound Effect".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Sound_Effect
type S2CSound struct {
	SoundEvent      ns.SoundEvent
	SoundCategory   ns.VarInt
	EffectPositionX ns.Int32
	EffectPositionY ns.Int32
	EffectPositionZ ns.Int32
	Volume          ns.Float32
	Pitch           ns.Float32
	Seed            ns.Int64
}

func (p *S2CSound) Read(buf *ns.PacketBuffer) error {
	var err error
	if err = p.SoundEvent.Decode(buf); err != nil {
		return err
	}
	if p.SoundCategory, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.EffectPositionX, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.EffectPositionY, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.EffectPositionZ, err = buf.ReadInt32(); err != nil {
		return err
	}
	if p.Volume, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.Seed, err = buf.ReadInt64()
	return err
}

func (p *S2CSound) Write(buf *ns.PacketBuffer) error {
	if err := p.SoundEvent.Encode(buf); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.SoundCategory); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.EffectPositionX); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.EffectPositionY); err != nil {
		return err
	}
	if err := buf.WriteInt32(p.EffectPositionZ); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Volume); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	return buf.WriteInt64(p.Seed)
}

// S2CStartConfiguration represents "Start Configuration".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Start_Configuration
type S2CStartConfiguration struct{}

func (p *S2CStartConfiguration) Read(*ns.PacketBuffer) error  { return nil }
func (p *S2CStartConfiguration) Write(*ns.PacketBuffer) error { return nil }

// S2CStopSound represents "Stop Sound".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Stop_Sound
type S2CStopSound struct {
	Flags  ns.Int8
	Source ns.VarInt
	Sound  ns.Identifier
}

func (p *S2CStopSound) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Flags, err = buf.ReadInt8(); err != nil {
		return err
	}
	if p.Flags&0x01 != 0 {
		if p.Source, err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	if p.Flags&0x02 != 0 {
		p.Sound, err = buf.ReadIdentifier()
	}
	return err
}

func (p *S2CStopSound) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteInt8(p.Flags); err != nil {
		return err
	}
	if p.Flags&0x01 != 0 {
		if err := buf.WriteVarInt(p.Source); err != nil {
			return err
		}
	}
	if p.Flags&0x02 != 0 {
		return buf.WriteIdentifier(p.Sound)
	}
	return nil
}

// S2CStoreCookiePlay represents "Store Cookie (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Store_Cookie_(Play)
type S2CStoreCookiePlay struct {
	Key     ns.Identifier
	Payload ns.ByteArray
}

func (p *S2CStoreCookiePlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Key, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	p.Payload, err = buf.ReadByteArray(5120)
	return err
}

func (p *S2CStoreCookiePlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteIdentifier(p.Key); err != nil {
		return err
	}
	return buf.WriteByteArray(p.Payload)
}

// S2CSystemChat represents "System Chat Message".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#System_Chat_Message
type S2CSystemChat struct {
	Content ns.TextComponent
	Overlay ns.Boolean
}

func (p *S2CSystemChat) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Content, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	p.Overlay, err = buf.ReadBool()
	return err
}

func (p *S2CSystemChat) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.Content); err != nil {
		return err
	}
	return buf.WriteBool(p.Overlay)
}

// S2CTabList represents "Set Tab List Header And Footer".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Tab_List_Header_And_Footer
type S2CTabList struct {
	Header ns.TextComponent
	Footer ns.TextComponent
}

func (p *S2CTabList) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Header, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	p.Footer, err = buf.ReadTextComponent()
	return err
}

func (p *S2CTabList) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.Header); err != nil {
		return err
	}
	return buf.WriteTextComponent(p.Footer)
}

// S2CTagQuery represents "Tag Query Response".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Tag_Query_Response
type S2CTagQuery struct {
	TransactionID ns.VarInt
	NBT           nbt.Tag
}

func (p *S2CTagQuery) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TransactionID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	// inline network NBT (no length prefix)
	p.NBT, err = buf.ReadNBT()
	return err
}

func (p *S2CTagQuery) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.TransactionID); err != nil {
		return err
	}
	return buf.WriteNBT(p.NBT)
}

// S2CTakeItemEntity represents "Pickup Item".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Pickup_Item
type S2CTakeItemEntity struct {
	CollectedEntityID ns.VarInt
	CollectorEntityID ns.VarInt
	PickupItemCount   ns.VarInt
}

func (p *S2CTakeItemEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.CollectedEntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.CollectorEntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.PickupItemCount, err = buf.ReadVarInt()
	return err
}

func (p *S2CTakeItemEntity) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.CollectedEntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.CollectorEntityID); err != nil {
		return err
	}
	return buf.WriteVarInt(p.PickupItemCount)
}

// S2CTeleportEntity represents "Synchronize Vehicle Position".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Synchronize_Vehicle_Position
type S2CTeleportEntity struct {
	EntityID  ns.VarInt
	X         ns.Float64
	Y         ns.Float64
	Z         ns.Float64
	VelocityX ns.Float64
	VelocityY ns.Float64
	VelocityZ ns.Float64
	Yaw       ns.Float32
	Pitch     ns.Float32
	Flags     ns.Int8
	OnGround  ns.Boolean
}

func (p *S2CTeleportEntity) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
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
	if p.VelocityX, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.VelocityY, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.VelocityZ, err = buf.ReadFloat64(); err != nil {
		return err
	}
	if p.Yaw, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Pitch, err = buf.ReadFloat32(); err != nil {
		return err
	}
	if p.Flags, err = buf.ReadInt8(); err != nil {
		return err
	}
	p.OnGround, err = buf.ReadBool()
	return err
}

func (p *S2CTeleportEntity) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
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
	if err := buf.WriteFloat64(p.VelocityX); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.VelocityY); err != nil {
		return err
	}
	if err := buf.WriteFloat64(p.VelocityZ); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Yaw); err != nil {
		return err
	}
	if err := buf.WriteFloat32(p.Pitch); err != nil {
		return err
	}
	if err := buf.WriteInt8(p.Flags); err != nil {
		return err
	}
	return buf.WriteBool(p.OnGround)
}

// S2CTestInstanceBlockStatus represents "Test Instance Block Status".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Test_Instance_Block_Status
type S2CTestInstanceBlockStatus struct {
	Status ns.TextComponent
	Size   ns.PrefixedOptional[[3]ns.VarInt]
}

func (p *S2CTestInstanceBlockStatus) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Status, err = buf.ReadTextComponent(); err != nil {
		return err
	}
	return p.Size.DecodeWith(buf, func(b *ns.PacketBuffer) (size [3]ns.VarInt, err error) {
		for i := range size {
			if size[i], err = b.ReadVarInt(); err != nil {
				return size, err
			}
		}
		return size, nil
	})
}

func (p *S2CTestInstanceBlockStatus) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteTextComponent(p.Status); err != nil {
		return err
	}
	return p.Size.EncodeWith(buf, func(b *ns.PacketBuffer, size [3]ns.VarInt) error {
		for _, v := range size {
			if err := b.WriteVarInt(v); err != nil {
				return err
			}
		}
		return nil
	})
}

// S2CTickingState represents "Set Ticking State".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Set_Ticking_State
type S2CTickingState struct {
	TickRate ns.Float32
	IsFrozen ns.Boolean
}

func (p *S2CTickingState) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.TickRate, err = buf.ReadFloat32(); err != nil {
		return err
	}
	p.IsFrozen, err = buf.ReadBool()
	return err
}

func (p *S2CTickingState) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteFloat32(p.TickRate); err != nil {
		return err
	}
	return buf.WriteBool(p.IsFrozen)
}

// S2CTickingStep represents "Step Tick".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Step_Tick
type S2CTickingStep struct {
	TickSteps ns.VarInt
}

func (p *S2CTickingStep) Read(buf *ns.PacketBuffer) error {
	var err error
	p.TickSteps, err = buf.ReadVarInt()
	return err
}

func (p *S2CTickingStep) Write(buf *ns.PacketBuffer) error {
	return buf.WriteVarInt(p.TickSteps)
}

// S2CTransferPlay represents "Transfer (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Transfer_(Play)
type S2CTransferPlay struct {
	Host       ns.String
	Port       ns.VarInt
	Properties map[ns.String]ns.String
}

func (p *S2CTransferPlay) Read(buf *ns.PacketBuffer) error {
	return (*S2CTransferConfiguration)(p).Read(buf)
}

func (p *S2CTransferPlay) Write(buf *ns.PacketBuffer) error {
	return (*S2CTransferConfiguration)(p).Write(buf)
}

// S2CUpdateAdvancements represents "Update Advancements".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Advancements
type S2CUpdateAdvancements struct {
	Reset            ns.Boolean
	Added            []PositionedAdvancement
	Removed          []ns.Identifier
	Progress         []AdvancementProgress
	ShowAdvancements ns.Boolean
}

func (p *S2CUpdateAdvancements) Read(buf *ns.PacketBuffer) error {
	return p.readAdvancements(buf)
}

func (p *S2CUpdateAdvancements) Write(buf *ns.PacketBuffer) error {
	return p.writeAdvancements(buf)
}

// S2CUpdateAttributes represents "Update Attributes".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Attributes
type S2CUpdateAttributes struct {
	EntityID   ns.VarInt
	Attributes []AttributeSnapshot
}

type AttributeSnapshot struct {
	Type      ns.VarInt
	Base      ns.Float64
	Modifiers []AttributeModifier
}

type AttributeModifier struct {
	ID        ns.Identifier
	Amount    ns.Float64
	Operation ns.VarInt
}

func (p *S2CUpdateAttributes) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 128 {
		return fmt.Errorf("attribute count %d outside 0..128", count)
	}
	p.Attributes = make([]AttributeSnapshot, count)
	for i := range p.Attributes {
		if err := p.Attributes[i].read(buf); err != nil {
			return fmt.Errorf("attribute %d: %w", i, err)
		}
	}
	return nil
}

func (p *S2CUpdateAttributes) Write(buf *ns.PacketBuffer) error {
	if len(p.Attributes) > 128 {
		return fmt.Errorf("attribute count %d exceeds 128", len(p.Attributes))
	}
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Attributes))); err != nil {
		return err
	}
	for i := range p.Attributes {
		if err := p.Attributes[i].write(buf); err != nil {
			return fmt.Errorf("attribute %d: %w", i, err)
		}
	}
	return nil
}

func (a *AttributeSnapshot) read(buf *ns.PacketBuffer) error {
	var err error
	if a.Type, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if a.Base, err = buf.ReadFloat64(); err != nil {
		return err
	}
	count, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if count < 0 || count > 1024 {
		return fmt.Errorf("modifier count %d outside 0..1024", count)
	}
	a.Modifiers = make([]AttributeModifier, count)
	for i := range a.Modifiers {
		modifier := &a.Modifiers[i]
		if modifier.ID, err = buf.ReadIdentifier(); err != nil {
			return err
		}
		if modifier.Amount, err = buf.ReadFloat64(); err != nil {
			return err
		}
		if modifier.Operation, err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	return nil
}

func (a *AttributeSnapshot) write(buf *ns.PacketBuffer) error {
	if len(a.Modifiers) > 1024 {
		return fmt.Errorf("modifier count %d exceeds 1024", len(a.Modifiers))
	}
	if err := buf.WriteVarInt(a.Type); err != nil {
		return err
	}
	if err := buf.WriteFloat64(a.Base); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(a.Modifiers))); err != nil {
		return err
	}
	for i := range a.Modifiers {
		modifier := &a.Modifiers[i]
		if err := buf.WriteIdentifier(modifier.ID); err != nil {
			return err
		}
		if err := buf.WriteFloat64(modifier.Amount); err != nil {
			return err
		}
		if err := buf.WriteVarInt(modifier.Operation); err != nil {
			return err
		}
	}
	return nil
}

// S2CUpdateMobEffect represents "Entity Effect".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Entity_Effect
type S2CUpdateMobEffect struct {
	EntityID  ns.VarInt
	EffectID  ns.VarInt
	Amplifier ns.VarInt
	Duration  ns.VarInt
	Flags     ns.Int8
}

func (p *S2CUpdateMobEffect) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.EffectID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Amplifier, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if p.Duration, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Flags, err = buf.ReadInt8()
	return err
}

func (p *S2CUpdateMobEffect) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.EffectID); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Amplifier); err != nil {
		return err
	}
	if err := buf.WriteVarInt(p.Duration); err != nil {
		return err
	}
	return buf.WriteInt8(p.Flags)
}

// S2CUpdateRecipes represents "Update Recipes".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Recipes
type S2CUpdateRecipes struct {
	PropertySets       []RecipePropertySet
	StonecutterRecipes []StonecutterRecipeEntry
}

func (p *S2CUpdateRecipes) Read(buf *ns.PacketBuffer) error {
	propertyCount, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if propertyCount < 0 || propertyCount > 1024 {
		return fmt.Errorf("invalid recipe property set count %d", propertyCount)
	}
	p.PropertySets = make([]RecipePropertySet, propertyCount)
	for i := range p.PropertySets {
		if p.PropertySets[i].Key, err = buf.ReadIdentifier(); err != nil {
			return err
		}
		itemCount, err := buf.ReadVarInt()
		if err != nil {
			return err
		}
		if itemCount < 0 || itemCount > 65536 {
			return fmt.Errorf("invalid recipe property item count %d", itemCount)
		}
		p.PropertySets[i].Items = make([]ns.VarInt, itemCount)
		for n := range p.PropertySets[i].Items {
			if p.PropertySets[i].Items[n], err = buf.ReadVarInt(); err != nil {
				return err
			}
		}
	}
	stonecutterCount, err := buf.ReadVarInt()
	if err != nil {
		return err
	}
	if stonecutterCount < 0 || stonecutterCount > 65536 {
		return fmt.Errorf("invalid stonecutter recipe count %d", stonecutterCount)
	}
	p.StonecutterRecipes = make([]StonecutterRecipeEntry, stonecutterCount)
	for i := range p.StonecutterRecipes {
		if err := p.StonecutterRecipes[i].read(buf); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CUpdateRecipes) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.PropertySets))); err != nil {
		return err
	}
	for _, property := range p.PropertySets {
		if err := buf.WriteIdentifier(property.Key); err != nil {
			return err
		}
		if err := buf.WriteVarInt(ns.VarInt(len(property.Items))); err != nil {
			return err
		}
		for _, item := range property.Items {
			if err := buf.WriteVarInt(item); err != nil {
				return err
			}
		}
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.StonecutterRecipes))); err != nil {
		return err
	}
	for _, recipe := range p.StonecutterRecipes {
		if err := recipe.write(buf); err != nil {
			return err
		}
	}
	return nil
}

// S2CUpdateTagsPlay represents "Update Tags (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Update_Tags_(Play)
type S2CUpdateTagsPlay struct {
	ArrayOfTags []TagRegistry
}

// Read uses the configuration-phase codec; vanilla shares it between phases.
func (p *S2CUpdateTagsPlay) Read(buf *ns.PacketBuffer) error {
	return (*S2CUpdateTagsConfiguration)(p).Read(buf)
}

func (p *S2CUpdateTagsPlay) Write(buf *ns.PacketBuffer) error {
	return (*S2CUpdateTagsConfiguration)(p).Write(buf)
}

// S2CProjectilePower represents "Projectile Power".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Projectile_Power
type S2CProjectilePower struct {
	EntityID ns.VarInt
	Power    ns.Float64
}

func (p *S2CProjectilePower) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.EntityID, err = buf.ReadVarInt(); err != nil {
		return err
	}
	p.Power, err = buf.ReadFloat64()
	return err
}

func (p *S2CProjectilePower) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.EntityID); err != nil {
		return err
	}
	return buf.WriteFloat64(p.Power)
}

// S2CCustomReportDetailsPlay represents "Custom Report Details (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Custom_Report_Details
type S2CCustomReportDetailsPlay struct {
	Details []CustomReportDetail
}

// Read uses the configuration-phase codec; vanilla shares it between phases.
func (p *S2CCustomReportDetailsPlay) Read(buf *ns.PacketBuffer) error {
	return (*S2CCustomReportDetailsConfiguration)(p).Read(buf)
}

func (p *S2CCustomReportDetailsPlay) Write(buf *ns.PacketBuffer) error {
	return (*S2CCustomReportDetailsConfiguration)(p).Write(buf)
}

// S2CServerLinksPlay represents "Server Links (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Server_Links
type S2CServerLinksPlay struct {
	Links []ServerLink
}

// Read uses the configuration-phase codec; vanilla shares it between phases.
func (p *S2CServerLinksPlay) Read(buf *ns.PacketBuffer) error {
	return (*S2CServerLinksConfiguration)(p).Read(buf)
}

func (p *S2CServerLinksPlay) Write(buf *ns.PacketBuffer) error {
	return (*S2CServerLinksConfiguration)(p).Write(buf)
}

// Waypoint operations (ClientboundTrackedWaypointPacket.Operation).
const (
	WaypointTrack ns.VarInt = iota
	WaypointUntrack
	WaypointUpdate
)

// Tracked waypoint kinds (TrackedWaypoint.Type).
const (
	WaypointEmpty ns.VarInt = iota
	WaypointVec3i
	WaypointChunk
	WaypointAzimuth
)

// S2CWaypoint represents "Waypoint" (ClientboundTrackedWaypointPacket): a
// locator bar waypoint tracked, updated or untracked.
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Waypoint
type S2CWaypoint struct {
	Operation ns.VarInt
	// The identifier is the source's UUID when IsUUID, else Name.
	IsUUID bool
	UUID   ns.UUID
	Name   ns.String
	// Icon (Waypoint.Icon): the waypoint_style_asset key and an optional RGB color.
	Style    ns.Identifier
	HasColor bool
	Color    int32
	Type     ns.VarInt
	// X, Y, Z are the block (Vec3i) or chunk (X, Z) position; Angle the azimuth in radians.
	X, Y, Z ns.VarInt
	Angle   ns.Float32
}

func (p *S2CWaypoint) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.Operation, err = buf.ReadVarInt(); err != nil {
		return err
	}
	isUUID, err := buf.ReadBool()
	if err != nil {
		return err
	}
	if p.IsUUID = bool(isUUID); p.IsUUID {
		p.UUID, err = buf.ReadUUID()
	} else {
		p.Name, err = buf.ReadString(32767)
	}
	if err != nil {
		return err
	}
	if p.Style, err = buf.ReadIdentifier(); err != nil {
		return err
	}
	hasColor, err := buf.ReadBool()
	if err != nil {
		return err
	}
	p.HasColor, p.Color = bool(hasColor), 0
	if p.HasColor {
		var rgb [3]byte
		if _, err := io.ReadFull(buf, rgb[:]); err != nil {
			return err
		}
		p.Color = int32(rgb[0])<<16 | int32(rgb[1])<<8 | int32(rgb[2])
	}
	if p.Type, err = buf.ReadVarInt(); err != nil {
		return err
	}
	switch p.Type {
	case WaypointVec3i:
		if p.X, err = buf.ReadVarInt(); err != nil {
			return err
		}
		if p.Y, err = buf.ReadVarInt(); err != nil {
			return err
		}
		p.Z, err = buf.ReadVarInt()
	case WaypointChunk:
		if p.X, err = buf.ReadVarInt(); err != nil {
			return err
		}
		p.Z, err = buf.ReadVarInt()
	case WaypointAzimuth:
		p.Angle, err = buf.ReadFloat32()
	}
	return err
}

func (p *S2CWaypoint) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.Operation); err != nil {
		return err
	}
	if err := buf.WriteBool(ns.Boolean(p.IsUUID)); err != nil {
		return err
	}
	var err error
	if p.IsUUID {
		err = buf.WriteUUID(p.UUID)
	} else {
		err = buf.WriteString(p.Name)
	}
	if err != nil {
		return err
	}
	if err := buf.WriteIdentifier(p.Style); err != nil {
		return err
	}
	if err := buf.WriteBool(ns.Boolean(p.HasColor)); err != nil {
		return err
	}
	if p.HasColor {
		if _, err := buf.Write([]byte{byte(p.Color >> 16), byte(p.Color >> 8), byte(p.Color)}); err != nil {
			return err
		}
	}
	if err := buf.WriteVarInt(p.Type); err != nil {
		return err
	}
	switch p.Type {
	case WaypointVec3i:
		if err := buf.WriteVarInt(p.X); err != nil {
			return err
		}
		if err := buf.WriteVarInt(p.Y); err != nil {
			return err
		}
		return buf.WriteVarInt(p.Z)
	case WaypointChunk:
		if err := buf.WriteVarInt(p.X); err != nil {
			return err
		}
		return buf.WriteVarInt(p.Z)
	case WaypointAzimuth:
		return buf.WriteFloat32(p.Angle)
	}
	return nil
}

// S2CClearDialogPlay represents "Clear Dialog (play)".
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Clear_Dialog_(Play)
type S2CClearDialogPlay struct{}

func (p *S2CClearDialogPlay) Read(*ns.PacketBuffer) error  { return nil }
func (p *S2CClearDialogPlay) Write(*ns.PacketBuffer) error { return nil }

// S2CShowDialogPlay represents "Show Dialog (play)": a minecraft:dialog
// holder (Dialog.STREAM_CODEC).
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Show_Dialog_(Play)
type S2CShowDialogPlay struct {
	// DialogID is the registry protocol id + 1, or 0 for the inline Dialog.
	DialogID ns.VarInt
	// Dialog is the inline definition (network NBT) when DialogID is 0.
	Dialog nbt.Tag
}

func (p *S2CShowDialogPlay) Read(buf *ns.PacketBuffer) error {
	var err error
	if p.DialogID, err = buf.ReadVarInt(); err != nil || p.DialogID != 0 {
		return err
	}
	p.Dialog, err = buf.ReadNBT()
	return err
}

func (p *S2CShowDialogPlay) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(p.DialogID); err != nil || p.DialogID != 0 {
		return err
	}
	return buf.WriteNBT(p.Dialog)
}

// S2CGameRuleValues represents "Game Rule Values" (new in 26.1).
// Sent by the server to inform the client of current game rule values.
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Game_Rule_Values
type S2CGameRuleValues struct {
	Values []GameRuleEntry
}

// GameRuleEntry represents a single game rule key-value pair.
type GameRuleEntry struct {
	Key   ns.Identifier
	Value ns.String
}

func (p *S2CGameRuleValues) Read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "game rule", maxListCount)
	if err != nil {
		return err
	}
	p.Values = make([]GameRuleEntry, count)
	for i := range p.Values {
		if p.Values[i].Key, err = buf.ReadIdentifier(); err != nil {
			return err
		}
		if p.Values[i].Value, err = buf.ReadString(32767); err != nil {
			return err
		}
	}
	return nil
}

func (p *S2CGameRuleValues) Write(buf *ns.PacketBuffer) error {
	if err := buf.WriteVarInt(ns.VarInt(len(p.Values))); err != nil {
		return err
	}
	for _, v := range p.Values {
		if err := buf.WriteIdentifier(v.Key); err != nil {
			return err
		}
		if err := buf.WriteString(v.Value); err != nil {
			return err
		}
	}
	return nil
}

// S2CLowDiskSpaceWarning represents "Low Disk Space Warning" (new in 26.1).
// Empty packet sent when the server is running low on disk space.
//
// https://minecraft.wiki/w/Java_Edition_protocol/Packets#Low_Disk_Space_Warning
type S2CLowDiskSpaceWarning struct{}

func (p *S2CLowDiskSpaceWarning) Read(buf *ns.PacketBuffer) error  { return nil }
func (p *S2CLowDiskSpaceWarning) Write(buf *ns.PacketBuffer) error { return nil }
