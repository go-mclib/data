package packets

import (
	"errors"
	"fmt"

	"github.com/go-mclib/data/registries"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

// Command node flag bits (ClientboundCommandsPacket).
const (
	CommandNodeTypeMask          byte = 0x03
	CommandNodeRoot              byte = 0
	CommandNodeLiteral           byte = 1
	CommandNodeArgument          byte = 2
	CommandNodeExecutable        byte = 0x04
	CommandNodeRedirect          byte = 0x08
	CommandNodeCustomSuggestions byte = 0x10
	CommandNodeRestricted        byte = 0x20
)

// CommandNode is one Brigadier node of the commands graph. Children and
// Redirect index the packet's Nodes slice in both configuration and play.
type CommandNode struct {
	Flags    byte
	Children []ns.VarInt
	// Redirect is meaningful when Flags has CommandNodeRedirect.
	Redirect ns.VarInt
	// Name is the literal or argument name (absent for the root).
	Name ns.String
	// ParserID (a command_argument_type registry id) and Properties describe
	// argument nodes.
	ParserID   ns.VarInt
	Properties CommandParserProperties
	// SuggestionsType names a command_suggestion_type when the custom
	// suggestions flag is set. Only minecraft:literal carries values.
	SuggestionsType  ns.Identifier
	SuggestionValues []string
}

// Type returns the node type bits of Flags.
func (n *CommandNode) Type() byte { return n.Flags & CommandNodeTypeMask }

// CommandParserProperties holds the parser-specific properties an argument
// node carries (SerializableArgumentTypes). Singleton parsers have none.
type CommandParserProperties struct {
	// Flags indicate which numeric bounds are present (min 0x01, max 0x02).
	// For entity they select single (0x01) or players only (0x02).
	// For score_holder bit 0x01 allows multiple holders.
	Flags byte
	// IntMin and IntMax bound whole numbers, including time in ticks.
	IntMin, IntMax int64
	// FloatMin and FloatMax bound floating point arguments.
	FloatMin, FloatMax float64
	// CenterCorrect centers integer coordinates for vec2 and vec3.
	CenterCorrect bool
	// Registry is the key used by resource and tag parsers.
	Registry ns.Identifier
	// ContextKeySet identifies the loot context for validating an argument.
	ContextKeySet ns.Identifier
	// Pattern and its optional error component belong to minecraft:pattern.
	Pattern      ns.String
	PatternError *ns.TextComponent
}

// Numeric parser and entity parser property flags.
const (
	CommandNumberHasMin      byte = 0x01
	CommandNumberHasMax      byte = 0x02
	CommandEntitySingle      byte = 0x01
	CommandEntityPlayersOnly byte = 0x02
)

func (p *S2CCommandsPlay) read(buf *ns.PacketBuffer) error {
	count, err := readCount(buf, "command node", maxListCount)
	if err != nil {
		return err
	}
	p.Nodes = make([]CommandNode, count)
	for i := range p.Nodes {
		if err := p.Nodes[i].read(buf, count); err != nil {
			return fmt.Errorf("command node %d: %w", i, err)
		}
	}
	if p.RootIndex, err = buf.ReadVarInt(); err != nil {
		return err
	}
	if err := p.validate(); err != nil {
		return err
	}
	// Vanilla's PacketDecoder rejects a frame the packet did not consume.
	if _, err := buf.ReadByte(); err == nil {
		return errors.New("trailing command graph bytes")
	}
	return nil
}

func (p *S2CCommandsPlay) write(buf *ns.PacketBuffer) error {
	if len(p.Nodes) > maxListCount {
		return fmt.Errorf("command node count %d exceeds %d", len(p.Nodes), maxListCount)
	}
	if err := p.validate(); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(p.Nodes))); err != nil {
		return err
	}
	for i := range p.Nodes {
		if err := p.Nodes[i].write(buf); err != nil {
			return fmt.Errorf("command node %d: %w", i, err)
		}
	}
	return buf.WriteVarInt(p.RootIndex)
}

// validate checks node references before following them.
func (p *S2CCommandsPlay) validate() error {
	count := ns.VarInt(len(p.Nodes))
	for i := range p.Nodes {
		n := &p.Nodes[i]
		if n.Type() == CommandNodeTypeMask {
			return fmt.Errorf("command node %d: invalid type", i)
		}
		if n.Flags&CommandNodeCustomSuggestions != 0 && n.Type() != CommandNodeArgument {
			return fmt.Errorf("command node %d: suggestions on non-argument node", i)
		}
		for _, child := range n.Children {
			if child < 0 || child >= count {
				return fmt.Errorf("command node %d: child %d out of bounds", i, child)
			}
		}
		if n.Flags&CommandNodeRedirect != 0 && (n.Redirect < 0 || n.Redirect >= count) {
			return fmt.Errorf("command node %d: redirect %d out of bounds", i, n.Redirect)
		}
	}
	if p.RootIndex < 0 || p.RootIndex >= count || p.Nodes[p.RootIndex].Type() != CommandNodeRoot {
		return fmt.Errorf("invalid command root %d", p.RootIndex)
	}
	// Vanilla builds redirect targets first, then resolves children. Check
	// each relation separately so "execute run" may redirect to the root.
	state := make([]byte, len(p.Nodes))
	for _, redirects := range [...]bool{false, true} {
		if redirects {
			clear(state)
		}
		for i := range p.Nodes {
			if p.cyclic(ns.VarInt(i), state, redirects) {
				return fmt.Errorf("cycle in command tree at node %d", i)
			}
		}
	}
	return nil
}

func (p *S2CCommandsPlay) cyclic(id ns.VarInt, state []byte, redirects bool) bool {
	const (
		visiting = 1
		done     = 2
	)
	if state[id] != 0 {
		return state[id] == visiting
	}
	state[id] = visiting
	n := &p.Nodes[id]
	if redirects {
		if n.Flags&CommandNodeRedirect != 0 && p.cyclic(n.Redirect, state, true) {
			return true
		}
	} else {
		for _, child := range n.Children {
			if p.cyclic(child, state, false) {
				return true
			}
		}
	}
	state[id] = done
	return false
}

func (n *CommandNode) read(buf *ns.PacketBuffer, nodes int) error {
	var err error
	if n.Flags, err = buf.ReadByte(); err != nil {
		return err
	}
	children, err := readCount(buf, "command child", nodes)
	if err != nil {
		return err
	}
	n.Children = make([]ns.VarInt, children)
	for i := range n.Children {
		if n.Children[i], err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	if n.Flags&CommandNodeRedirect != 0 {
		if n.Redirect, err = buf.ReadVarInt(); err != nil {
			return err
		}
	}
	switch n.Type() {
	case CommandNodeLiteral:
		n.Name, err = buf.ReadString(32767)
		return err
	case CommandNodeArgument:
		if n.Name, err = buf.ReadString(32767); err != nil {
			return err
		}
		if n.ParserID, err = buf.ReadVarInt(); err != nil {
			return err
		}
		if err := n.Properties.read(buf, n.ParserID); err != nil {
			return err
		}
		if n.Flags&CommandNodeCustomSuggestions == 0 {
			return nil
		}
		n.SuggestionsType, err = readCommandKey(buf, registries.CommandSuggestionType)
		if err != nil || n.SuggestionsType != "minecraft:literal" {
			return err
		}
		count, err := readCount(buf, "literal suggestion", maxListCount)
		if err != nil {
			return err
		}
		n.SuggestionValues = make([]string, count)
		for i := range n.SuggestionValues {
			value, err := buf.ReadString(32767)
			if err != nil {
				return err
			}
			n.SuggestionValues[i] = string(value)
		}
		return nil
	case CommandNodeRoot:
		return nil
	default:
		return errors.New("invalid command node type")
	}
}

func (n *CommandNode) write(buf *ns.PacketBuffer) error {
	if err := buf.WriteByte(n.Flags); err != nil {
		return err
	}
	if err := buf.WriteVarInt(ns.VarInt(len(n.Children))); err != nil {
		return err
	}
	for _, child := range n.Children {
		if err := buf.WriteVarInt(child); err != nil {
			return err
		}
	}
	if n.Flags&CommandNodeRedirect != 0 {
		if err := buf.WriteVarInt(n.Redirect); err != nil {
			return err
		}
	}
	if n.Type() == CommandNodeRoot {
		return nil
	}
	if err := buf.WriteString(n.Name); err != nil {
		return err
	}
	if n.Type() != CommandNodeArgument {
		return nil
	}
	if err := buf.WriteVarInt(n.ParserID); err != nil {
		return err
	}
	if err := n.Properties.write(buf, n.ParserID); err != nil {
		return err
	}
	if n.Flags&CommandNodeCustomSuggestions == 0 {
		return nil
	}
	if err := writeCommandKey(buf, registries.CommandSuggestionType, n.SuggestionsType); err != nil {
		return err
	}
	if n.SuggestionsType != "minecraft:literal" {
		return nil
	}
	if len(n.SuggestionValues) > maxListCount {
		return fmt.Errorf("too many literal suggestions: %d", len(n.SuggestionValues))
	}
	if err := buf.WriteVarInt(ns.VarInt(len(n.SuggestionValues))); err != nil {
		return err
	}
	for _, value := range n.SuggestionValues {
		if err := buf.WriteString(ns.String(value)); err != nil {
			return err
		}
	}
	return nil
}

// Commands use built-in registry IDs in both states, before any datapack sync.
func readCommandKey(buf *ns.PacketBuffer, registry *registries.Registry) (ns.Identifier, error) {
	id, err := buf.ReadVarInt()
	if err != nil {
		return "", err
	}
	name := registry.ByID(int32(id))
	if name == "" {
		return "", fmt.Errorf("unknown %s ID %d", registry.Identifier, id)
	}
	return ns.Identifier(name), nil
}

func writeCommandKey(buf *ns.PacketBuffer, registry *registries.Registry, name ns.Identifier) error {
	id := registry.Get(string(name))
	if id < 0 {
		return fmt.Errorf("unknown %s entry %q", registry.Identifier, name)
	}
	return buf.WriteVarInt(ns.VarInt(id))
}

// commandParser resolves a parser id. Unknown parsers cannot be skipped:
// property lengths are not on the wire.
func commandParser(id ns.VarInt) (string, error) {
	name := registries.CommandArgumentType.ByID(int32(id))
	if name == "" {
		return "", fmt.Errorf("unsupported command parser ID %d", id)
	}
	return name, nil
}

func (p *CommandParserProperties) read(buf *ns.PacketBuffer, id ns.VarInt) error {
	parser, err := commandParser(id)
	if err != nil {
		return err
	}
	switch parser {
	case "minecraft:float", "minecraft:double", "minecraft:integer", "minecraft:long", "minecraft:time":
		if p.Flags, err = buf.ReadByte(); err != nil {
			return err
		}
		if p.Flags&^(CommandNumberHasMin|CommandNumberHasMax) != 0 {
			return errors.New("invalid numeric parser flags")
		}
		if p.Flags&CommandNumberHasMin != 0 {
			if err := readCommandBound(buf, parser, &p.IntMin, &p.FloatMin); err != nil {
				return err
			}
		}
		if p.Flags&CommandNumberHasMax != 0 {
			if err := readCommandBound(buf, parser, &p.IntMax, &p.FloatMax); err != nil {
				return err
			}
		}
	case "minecraft:vec2", "minecraft:vec3":
		center, err := buf.ReadBool()
		p.CenterCorrect = bool(center)
		return err
	case "minecraft:pattern":
		if p.Pattern, err = buf.ReadString(32767); err != nil {
			return err
		}
		present, err := buf.ReadBool()
		if err != nil || !present {
			return err
		}
		message, err := buf.ReadTextComponent()
		if err != nil {
			return err
		}
		p.PatternError = &message
	case "minecraft:entity":
		if p.Flags, err = buf.ReadByte(); err != nil {
			return err
		}
		if p.Flags&^(CommandEntitySingle|CommandEntityPlayersOnly) != 0 {
			return errors.New("invalid entity parser flags")
		}
	case "minecraft:score_holder":
		p.Flags, err = buf.ReadByte()
	case "minecraft:context_float_provider", "minecraft:context_int_provider", "minecraft:loot_table", "minecraft:loot_predicate", "minecraft:loot_modifier", "minecraft:slot_source":
		p.ContextKeySet, err = readCommandKey(buf, registries.ContextKeySet)
	case "minecraft:resource_or_tag", "minecraft:resource", "minecraft:resource_selector":
		p.Registry, err = buf.ReadIdentifier()
	}
	return err
}

func readCommandBound(buf *ns.PacketBuffer, parser string, i *int64, f *float64) error {
	switch parser {
	case "minecraft:float":
		v, err := buf.ReadFloat32()
		*f = float64(v)
		return err
	case "minecraft:double":
		v, err := buf.ReadFloat64()
		*f = float64(v)
		return err
	case "minecraft:integer", "minecraft:time":
		v, err := buf.ReadInt32()
		*i = int64(v)
		return err
	default: // minecraft:long
		v, err := buf.ReadInt64()
		*i = int64(v)
		return err
	}
}

func (p *CommandParserProperties) write(buf *ns.PacketBuffer, id ns.VarInt) error {
	parser, err := commandParser(id)
	if err != nil {
		return err
	}
	switch parser {
	case "minecraft:float", "minecraft:double", "minecraft:integer", "minecraft:long", "minecraft:time":
		if err := buf.WriteByte(p.Flags); err != nil {
			return err
		}
		if p.Flags&CommandNumberHasMin != 0 {
			if err := writeCommandBound(buf, parser, p.IntMin, p.FloatMin); err != nil {
				return err
			}
		}
		if p.Flags&CommandNumberHasMax != 0 {
			return writeCommandBound(buf, parser, p.IntMax, p.FloatMax)
		}
		return nil
	case "minecraft:vec2", "minecraft:vec3":
		return buf.WriteBool(ns.Boolean(p.CenterCorrect))
	case "minecraft:pattern":
		if err := buf.WriteString(p.Pattern); err != nil {
			return err
		}
		if err := buf.WriteBool(ns.Boolean(p.PatternError != nil)); err != nil {
			return err
		}
		if p.PatternError != nil {
			return buf.WriteTextComponent(*p.PatternError)
		}
	case "minecraft:entity", "minecraft:score_holder":
		return buf.WriteByte(p.Flags)
	case "minecraft:context_float_provider", "minecraft:context_int_provider", "minecraft:loot_table", "minecraft:loot_predicate", "minecraft:loot_modifier", "minecraft:slot_source":
		return writeCommandKey(buf, registries.ContextKeySet, p.ContextKeySet)
	case "minecraft:resource_or_tag", "minecraft:resource", "minecraft:resource_selector":
		return buf.WriteIdentifier(p.Registry)
	}
	return nil
}

func writeCommandBound(buf *ns.PacketBuffer, parser string, i int64, f float64) error {
	switch parser {
	case "minecraft:float":
		return buf.WriteFloat32(ns.Float32(f))
	case "minecraft:double":
		return buf.WriteFloat64(ns.Float64(f))
	case "minecraft:integer", "minecraft:time":
		return buf.WriteInt32(ns.Int32(i))
	default: // minecraft:long
		return buf.WriteInt64(ns.Int64(i))
	}
}
