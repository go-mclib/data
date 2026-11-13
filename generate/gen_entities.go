package main

import (
	"cmp"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// generateEntities emits the per-entity mob category map from the mod's
// entities.json (the game's own EntityType.getCategory()).
func generateEntities(ents map[string]mcdumpEntity, outPath string) {
	names := sortedKeys(ents)
	checkMinCount("mob categories", len(names), 100)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("entities"))
	sb.WriteString("var entityCategory = map[string]string{\n")
	for _, name := range names {
		fmt.Fprintf(&sb, "\t%q: %q,\n", name, cmp.Or(ents[name].Category, "misc"))
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("mob categories: %d entities\n", len(names))
}

// generateEntityMetadataDefaults emits every entity type's SynchedEntityData
// defined values (DataItem.initialValue) from the mod's entities.json, indexed by
// protocol id: the baseline of SynchedEntityData.getNonDefaultValues.
func generateEntityMetadataDefaults(ents map[string]mcdumpEntity, outPath string) {
	names := sortedKeys(ents)
	slices.SortFunc(names, func(a, b string) int { return cmp.Compare(ents[a].ProtocolID, ents[b].ProtocolID) })
	checkMinCount("entity metadata defaults", len(names), 100)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("entities"))
	sb.WriteString("// metadataDefaults holds each entity type's defined metadata values in index\n")
	sb.WriteString("// order, indexed by entity type protocol id.\n")
	sb.WriteString("var metadataDefaults = [...]Metadata{\n")
	for _, name := range names {
		e := ents[name]
		if len(e.MetadataDefaults) == 0 {
			panic(fmt.Errorf("entity %s has no metadata defaults", name))
		}
		fmt.Fprintf(&sb, "\t%d: { // %s\n", e.ProtocolID, name)
		for _, entry := range e.MetadataDefaults {
			data, err := hex.DecodeString(entry.Data)
			if err != nil {
				panic(fmt.Errorf("entity %s metadata %d: %w", name, entry.Index, err))
			}
			fmt.Fprintf(&sb, "\t\t{Index: %d, Serializer: %d, Data: %s},\n", entry.Index, entry.Serializer, byteSliceLiteral(data))
		}
		sb.WriteString("\t},\n")
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("entity metadata defaults: %d entities\n", len(names))
}

func byteSliceLiteral(data []byte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = fmt.Sprintf("0x%02x", b)
	}
	return "[]byte{" + strings.Join(parts, ", ") + "}"
}
