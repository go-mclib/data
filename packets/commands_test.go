package packets

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/go-mclib/data/registries"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

func parserID(t *testing.T, name string) ns.VarInt {
	t.Helper()
	id := registries.CommandArgumentType.Get(name)
	if id < 0 {
		t.Fatalf("parser %s not registered", name)
	}
	return ns.VarInt(id)
}

// commandGraphBytes crafts a graph exercising every node type, redirects,
// suggestions, the restricted flag and every parser property layout.
func commandGraphBytes(t *testing.T) ([]byte, S2CCommandsPlay) {
	t.Helper()
	b := ns.NewWriter()
	args := []struct {
		name  string
		write func()
		props CommandParserProperties
	}{
		{"minecraft:integer", func() { b.WriteByte(3); b.WriteInt32(-5); b.WriteInt32(7) }, CommandParserProperties{Flags: 3, IntMin: -5, IntMax: 7}},
		{"minecraft:long", func() { b.WriteByte(1); b.WriteInt64(-1 << 40) }, CommandParserProperties{Flags: 1, IntMin: -1 << 40}},
		{"minecraft:float", func() { b.WriteByte(1); b.WriteFloat32(0.5) }, CommandParserProperties{Flags: 1, FloatMin: 0.5}},
		{"minecraft:double", func() { b.WriteByte(2); b.WriteFloat64(2.25) }, CommandParserProperties{Flags: 2, FloatMax: 2.25}},
		{"minecraft:word", func() {}, CommandParserProperties{}},
		{"minecraft:quoted_string", func() {}, CommandParserProperties{}},
		{"minecraft:greedy_string", func() {}, CommandParserProperties{}},
		{"minecraft:pattern", func() { b.WriteString("[a-z]+"); b.WriteBool(false) }, CommandParserProperties{Pattern: "[a-z]+"}},
		{"minecraft:pattern", func() {
			b.WriteString("[0-9]+")
			b.WriteBool(true)
			b.WriteTextComponent(ns.TextComponent{Text: "Expected digits"})
		}, CommandParserProperties{Pattern: "[0-9]+", PatternError: &ns.TextComponent{Text: "Expected digits"}}},
		{"minecraft:vec2", func() { b.WriteBool(false) }, CommandParserProperties{}},
		{"minecraft:vec3", func() { b.WriteBool(true) }, CommandParserProperties{CenterCorrect: true}},
		{"minecraft:entity", func() { b.WriteByte(3) }, CommandParserProperties{Flags: 3}},
		{"minecraft:score_holder", func() { b.WriteByte(1) }, CommandParserProperties{Flags: 1}},
		{"minecraft:time", func() { b.WriteByte(0) }, CommandParserProperties{}},
		{"minecraft:time", func() { b.WriteByte(3); b.WriteInt32(0); b.WriteInt32(20) }, CommandParserProperties{Flags: 3, IntMax: 20}},
		{"minecraft:loot_table", func() { b.WriteVarInt(11) }, CommandParserProperties{ContextKeySet: "minecraft:fishing"}},
		{"minecraft:loot_predicate", func() { b.WriteVarInt(3) }, CommandParserProperties{ContextKeySet: "minecraft:command_predicate"}},
		{"minecraft:loot_modifier", func() { b.WriteVarInt(4) }, CommandParserProperties{ContextKeySet: "minecraft:command_modifier"}},
		{"minecraft:resource_or_tag", func() { b.WriteIdentifier("minecraft:block") }, CommandParserProperties{Registry: "minecraft:block"}},
		{"minecraft:resource", func() { b.WriteIdentifier("minecraft:mob_effect") }, CommandParserProperties{Registry: "minecraft:mob_effect"}},
		{"minecraft:resource_selector", func() { b.WriteIdentifier("minecraft:recipe") }, CommandParserProperties{Registry: "minecraft:recipe"}},
		{"minecraft:message", func() {}, CommandParserProperties{}},
	}
	want := S2CCommandsPlay{RootIndex: 0}
	nodes := 2 + len(args)
	b.WriteVarInt(ns.VarInt(nodes))
	// root -> literal "cmd" (restricted, executable) -> every argument
	b.WriteByte(0)
	b.WriteVarInt(1)
	b.WriteVarInt(1)
	want.Nodes = append(want.Nodes, CommandNode{Children: []ns.VarInt{1}})
	b.WriteByte(CommandNodeLiteral | CommandNodeExecutable | CommandNodeRestricted)
	b.WriteVarInt(ns.VarInt(len(args)))
	literal := CommandNode{Flags: CommandNodeLiteral | CommandNodeExecutable | CommandNodeRestricted, Name: "cmd"}
	for i := range args {
		b.WriteVarInt(ns.VarInt(2 + i))
		literal.Children = append(literal.Children, ns.VarInt(2+i))
	}
	b.WriteString("cmd")
	want.Nodes = append(want.Nodes, literal)
	for i, arg := range args {
		node := CommandNode{Flags: CommandNodeArgument, Children: []ns.VarInt{}, Name: ns.String("a" + string(rune('a'+i))), ParserID: parserID(t, arg.name), Properties: arg.props}
		if i == 0 {
			// redirect back to the literal, with a custom suggestion provider
			node.Flags |= CommandNodeRedirect | CommandNodeCustomSuggestions
			node.Redirect = 1
			node.SuggestionsType = "minecraft:ask_server"
		} else if i == 1 {
			node.Flags |= CommandNodeCustomSuggestions
			node.SuggestionsType = "minecraft:literal"
			node.SuggestionValues = []string{"1t", "1s"}
		}
		b.WriteByte(node.Flags)
		b.WriteVarInt(0)
		if i == 0 {
			b.WriteVarInt(1)
		}
		b.WriteString(node.Name)
		b.WriteVarInt(node.ParserID)
		arg.write()
		if i == 0 {
			b.WriteVarInt(0) // minecraft:ask_server
		} else if i == 1 {
			b.WriteVarInt(4) // literal
			b.WriteVarInt(2)
			b.WriteString("1t")
			b.WriteString("1s")
		}
		want.Nodes = append(want.Nodes, node)
	}
	b.WriteVarInt(0)
	want.Nodes[0].Children = []ns.VarInt{1}
	return b.Bytes(), want
}

func TestCommandsRoundTrip(t *testing.T) {
	raw, want := commandGraphBytes(t)
	var got S2CCommandsPlay
	if err := got.Read(ns.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded graph:\n got %+v\nwant %+v", got, want)
	}
	w := ns.NewWriter()
	if err := got.Write(w); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(w.Bytes(), raw) {
		t.Fatalf("re-encoded graph differs:\n got %x\nwant %x", w.Bytes(), raw)
	}
	var config S2CCommandsConfiguration
	if err := config.Read(ns.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(S2CCommandsPlay(config), want) {
		t.Fatal("configuration decoded a different command graph")
	}
	w = ns.NewWriter()
	if err := config.Write(w); err != nil || !bytes.Equal(w.Bytes(), raw) {
		t.Fatalf("configuration graph encoding: %x, %v", w.Bytes(), err)
	}
}

func TestCommandsRejectsMalformedGraphs(t *testing.T) {
	message := parserID(t, "minecraft:message")
	loot := parserID(t, "minecraft:loot_table")
	graph := func(build func(b *ns.PacketBuffer)) []byte {
		b := ns.NewWriter()
		build(b)
		return b.Bytes()
	}
	root := func(b *ns.PacketBuffer, children ...ns.VarInt) {
		b.WriteByte(0)
		b.WriteVarInt(ns.VarInt(len(children)))
		for _, c := range children {
			b.WriteVarInt(c)
		}
	}
	valid := graph(func(b *ns.PacketBuffer) { b.WriteVarInt(1); root(b); b.WriteVarInt(0) })
	for name, raw := range map[string][]byte{
		"child cycle":         {2, CommandNodeRoot, 1, 1, CommandNodeLiteral, 1, 1, 1, 'a', 0},
		"redirect cycle":      {2, CommandNodeRoot, 1, 1, CommandNodeLiteral | CommandNodeRedirect, 0, 1, 1, 'a', 0},
		"negative node count": graph(func(b *ns.PacketBuffer) { b.WriteVarInt(-1) }),
		"huge node count":     graph(func(b *ns.PacketBuffer) { b.WriteVarInt(1 << 30) }),
		"empty graph":         graph(func(b *ns.PacketBuffer) { b.WriteVarInt(0); b.WriteVarInt(0) }),
		"child count":         graph(func(b *ns.PacketBuffer) { b.WriteVarInt(1); b.WriteByte(0); b.WriteVarInt(2) }),
		"child bounds":        graph(func(b *ns.PacketBuffer) { b.WriteVarInt(1); root(b, 1); b.WriteVarInt(0) }),
		"redirect bounds": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(1)
			b.WriteByte(8)
			b.WriteVarInt(0)
			b.WriteVarInt(5)
			b.WriteVarInt(0)
		}),
		"root bounds": graph(func(b *ns.PacketBuffer) { b.WriteVarInt(1); root(b); b.WriteVarInt(1) }),
		"root type": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(1)
			b.WriteByte(1)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(0)
		}),
		"node type 3": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b)
			b.WriteByte(3)
			b.WriteVarInt(0)
			b.WriteVarInt(0)
		}),
		"literal suggestions": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(1 | 0x10)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(0)
		}),
		"unknown parser": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(2)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(1 << 20)
			b.WriteVarInt(0)
		}),
		"unknown context key set": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(2)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(loot)
			b.WriteVarInt(999)
			b.WriteVarInt(0)
		}),
		"unknown suggestion type": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(2 | 0x10)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(message)
			b.WriteVarInt(999)
			b.WriteVarInt(0)
		}),
		"negative literal suggestion count": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(2 | 0x10)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(message)
			b.WriteVarInt(4)
			b.WriteVarInt(-1)
			b.WriteVarInt(0)
		}),
		"missing suggestion": graph(func(b *ns.PacketBuffer) {
			b.WriteVarInt(2)
			root(b, 1)
			b.WriteByte(2 | 0x10)
			b.WriteVarInt(0)
			b.WriteString("x")
			b.WriteVarInt(message)
		}),
		"trailing byte": append(append([]byte{}, valid...), 1),
		"truncated":     valid[:len(valid)-1],
	} {
		var p S2CCommandsPlay
		if err := p.Read(ns.NewReader(raw)); err == nil {
			t.Errorf("%s: accepted %x", name, raw)
		}
	}
	var p S2CCommandsPlay
	if err := p.Read(ns.NewReader(valid)); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]S2CCommandsPlay{
		"root":           {Nodes: []CommandNode{{Flags: CommandNodeLiteral}}},
		"child":          {Nodes: []CommandNode{{Children: []ns.VarInt{3}}}},
		"unknown parser": {Nodes: []CommandNode{{Children: []ns.VarInt{1}}, {Flags: CommandNodeArgument, ParserID: 1 << 20}}},
		"context":        {Nodes: []CommandNode{{Children: []ns.VarInt{1}}, {Flags: CommandNodeArgument, ParserID: loot}}},
		"suggestions":    {Nodes: []CommandNode{{Children: []ns.VarInt{1}}, {Flags: CommandNodeArgument | CommandNodeCustomSuggestions, ParserID: message, SuggestionsType: "minecraft:missing"}}},
	} {
		if err := bad.Write(ns.NewWriter()); err == nil {
			t.Errorf("%s: serialized invalid graph", name)
		}
	}
}

func TestSignedCommandRejectsOversizedSignatureArray(t *testing.T) {
	for _, count := range []ns.VarInt{-1, 9} {
		b := ns.NewWriter()
		b.WriteString("msg alice hi")
		b.WriteInt64(0)
		b.WriteInt64(0)
		b.WriteVarInt(count)
		var p C2SChatCommandSigned
		if err := p.Read(ns.NewReader(b.Bytes())); err == nil {
			t.Fatalf("accepted signature count %d", count)
		}
	}
	p := C2SChatCommandSigned{Command: "msg alice hi", ArgumentSignatures: make([]CommandArgumentSignature, 9), Acknowledged: ns.NewFixedBitSet(20)}
	if err := p.Write(ns.NewWriter()); err == nil {
		t.Fatal("serialized oversized signature array")
	}
}
