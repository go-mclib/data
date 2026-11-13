package main

import (
	"fmt"
	"strings"
)

// generateLootTableIDs emits each block's and entity type's loot table id
// (BlockBehaviour.getLootTable, EntityType.getDefaultLootTable) from the
// mcdump dumps. Only ids that differ from the "<blocks|entities>/<path>"
// convention are listed; "" means the block or type has no loot table.
func generateLootTableIDs(blockDump *mcdumpBlocks, entityDump map[string]mcdumpEntity, blocksOut, entitiesOut string) {
	blockTables := make(map[string]string, len(blockDump.Blocks))
	for name, b := range blockDump.Blocks {
		blockTables[name] = b.LootTable
	}
	entityTables := make(map[string]string, len(entityDump))
	for name, e := range entityDump {
		entityTables[name] = e.LootTable
	}
	writeLootTableIDs("blocks", "LootTable", "BlockBehaviour.getLootTable", "blocks/", blockTables, blocksOut)
	writeLootTableIDs("entities", "DefaultLootTable", "EntityType.getDefaultLootTable", "entities/", entityTables, entitiesOut)
}

func writeLootTableIDs(pkg, fn, vanilla, prefix string, tables map[string]string, outPath string) {
	names := sortedKeys(tables)
	checkMinCount(pkg+" loot tables", len(names), 100)
	var sb strings.Builder
	sb.WriteString(generatedFileHeader(pkg))
	fmt.Fprintf(&sb, "// %s returns the loot table id of a registry name (%s);\n", fn, vanilla)
	sb.WriteString("// \"\" when it has none.\n")
	fmt.Fprintf(&sb, "func %s(name string) string {\n", fn)
	fmt.Fprintf(&sb, "\tif id, ok := %sLootTables[name]; ok {\n\t\treturn id\n\t}\n", pkg)
	fmt.Fprintf(&sb, "\tpath, _ := strings.CutPrefix(name, \"minecraft:\")\n")
	fmt.Fprintf(&sb, "\treturn \"minecraft:%s\" + path\n}\n\n", prefix)
	fmt.Fprintf(&sb, "// %sLootTables lists the ids that differ from \"minecraft:%s<path>\".\n", pkg, prefix)
	fmt.Fprintf(&sb, "var %sLootTables = map[string]string{\n", pkg)
	count := 0
	for _, name := range names {
		def := "minecraft:" + prefix + strings.TrimPrefix(name, "minecraft:")
		if tables[name] != def {
			fmt.Fprintf(&sb, "\t%q: %q,\n", name, tables[name])
			count++
		}
	}
	sb.WriteString("}\n")
	src := strings.Replace(sb.String(), "package "+pkg+"\n", "package "+pkg+"\n\nimport \"strings\"\n", 1)
	writeFile(outPath, src)
	fmt.Printf("%s loot tables: %d (%d non-default)\n", pkg, len(names), count)
}
