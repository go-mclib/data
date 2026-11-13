package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// generateRegistryData embeds vanilla registry entries as raw JSON. Synchronized
// entries become configuration packets; reloadable entries support item components
// whose values depend on their block context.
func generateRegistryData(datapackDir string, synchronized map[string][]datapackEntry, outPath string) {
	var sb strings.Builder
	sb.WriteString(generatedFileHeader("registries"))
	sb.WriteString("import \"encoding/json\"\n\n")

	sb.WriteString("// SynchronizedRegistryData contains the raw JSON data for each entry\n")
	sb.WriteString("// in each synchronized registry, from the vanilla datapack.\n")
	sb.WriteString("// Game logic reads datapack fields from it; S2CRegistryData packets use\n")
	sb.WriteString("// SynchronizedRegistryNetworkData instead.\n")
	sb.WriteString("var SynchronizedRegistryData = map[string]map[string]json.RawMessage{\n")
	for _, regID := range synchronizedRegistryIDs {
		writeRegistryData(&sb, regID, synchronized[regID])
	}
	sb.WriteString("}\n\n")
	sb.WriteString("// ReloadableRegistryData contains the vanilla reloadable registries\n")
	sb.WriteString("// (RegistryDataLoader.RELOADABLE_REGISTRIES): loot tables, predicates, item\n")
	sb.WriteString("// modifiers, slot sources and contextual number providers.\n")
	sb.WriteString("// These server-side registries are not sent in configuration packets.\n")
	sb.WriteString("var ReloadableRegistryData = map[string]map[string]json.RawMessage{\n")
	for _, regID := range []string{
		"minecraft:loot_table",
		"minecraft:predicate",
		"minecraft:context_float_provider",
		"minecraft:context_int_provider",
		"minecraft:item_modifier",
		"minecraft:slot_source",
	} {
		dir := filepath.Join(datapackDir, strings.TrimPrefix(regID, "minecraft:"))
		var entries []datapackEntry
		// vanilla ships no item modifiers or slot sources: an absent
		// directory is an empty registry
		if _, err := os.Stat(dir); err == nil {
			entries = datapackEntries(dir)
		}
		if regID == "minecraft:loot_table" {
			checkMinCount("loot tables", len(entries), 1000)
		}
		writeRegistryData(&sb, regID, entries)
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
}

func writeRegistryData(sb *strings.Builder, regID string, entries []datapackEntry) {
	fmt.Fprintf(sb, "\t%q: {\n", regID)
	for _, entry := range entries {
		data, err := os.ReadFile(entry.Path)
		if err != nil {
			panic(fmt.Errorf("load registry %s: %w", regID, err))
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, data); err != nil {
			panic(fmt.Errorf("load registry %s: %s: %w", regID, entry.Path, err))
		}
		fmt.Fprintf(sb, "\t\t%q: json.RawMessage(%q),\n", entry.ID, compact.String())
	}
	sb.WriteString("\t},\n")
}
