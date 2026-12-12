package main

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// generateDefaultComponentWire emits the prototype values of every item's
// passthrough components (those the typed Components fields cannot hold) in
// their network encoding (mcdump/items.json componentWire), deduplicated
// into a value table.
func generateDefaultComponentWire(mcdumpPath, metadataPath string, registries map[string]RegistryJSON, outPath string) {
	metadata := loadJSON[ComponentMetadataFile](metadataPath)
	items := loadJSON[map[string]struct {
		ComponentWire map[string]string `json:"componentWire"`
	}](mcdumpPath)
	itemRegistry := registries["minecraft:item"]
	componentRegistry := registries["minecraft:data_component_type"]
	checkMinCount("items with component wire data", len(items), 1000)

	valueIndex := map[string]int{}
	var values []string
	var sb, table strings.Builder
	sb.WriteString(generatedFileHeader("items"))
	sb.WriteString("// defaultComponentWire maps item IDs to their prototype passthrough\n")
	sb.WriteString("// components: component ID -> index into defaultComponentWireValues.\n")
	sb.WriteString("var defaultComponentWire = map[int32]map[int32]int32{\n")
	for _, name := range sortedKeys(items) {
		item, ok := itemRegistry.Entries[name]
		if !ok {
			panic("component wire: unknown item " + name)
		}
		type entry struct{ id, value int }
		var entries []entry
		// sorted components keep the value table's order stable across runs
		for _, component := range sortedKeys(items[name].ComponentWire) {
			encoded := items[name].ComponentWire[component]
			if !metadata.Components[component].Passthrough && !isEntityVariant(component, metadata) {
				continue
			}
			ct, ok := componentRegistry.Entries[component]
			if !ok {
				panic("component wire: unknown component " + component)
			}
			if _, err := hex.DecodeString(encoded); err != nil {
				panic(fmt.Sprintf("component wire %s %s: %v", name, component, err))
			}
			index, seen := valueIndex[encoded]
			if !seen {
				index = len(values)
				valueIndex[encoded] = index
				values = append(values, encoded)
			}
			entries = append(entries, entry{int(ct.ProtocolID), index})
		}
		slices.SortFunc(entries, func(a, b entry) int { return a.id - b.id })
		fmt.Fprintf(&sb, "\t%d: {", item.ProtocolID)
		for i, e := range entries {
			if i > 0 {
				sb.WriteString(", ")
			}
			fmt.Fprintf(&sb, "%d: %d", e.id, e.value)
		}
		fmt.Fprintf(&sb, "}, // %s\n", name)
	}
	sb.WriteString("}\n\n")

	sb.WriteString("// defaultComponentWireValues are the distinct encoded default values.\n")
	sb.WriteString("var defaultComponentWireValues = [][]byte{\n")
	for _, encoded := range values {
		data, _ := hex.DecodeString(encoded)
		table.Reset()
		for i, b := range data {
			if i > 0 {
				table.WriteString(", ")
			}
			fmt.Fprintf(&table, "0x%02x", b)
		}
		fmt.Fprintf(&sb, "\t{%s},\n", table.String())
	}
	sb.WriteString("}\n")
	writeFile(outPath, sb.String())
}
