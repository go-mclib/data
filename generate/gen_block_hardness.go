package main

import (
	"fmt"
	"strings"
)

// generateBlockHardness emits block hardness (destroy time) and requires-correct-tool
// from the mod's blocks.json. Hardness -1 means unbreakable; -2 (from the lookup)
// means the block isn't known.
func generateBlockHardness(dump *mcdumpBlocks, outPath string) {
	names := sortedKeys(dump.Blocks)
	checkMinCount("block hardness", len(names), 500)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))
	sb.WriteString("// Hardness returns the destroy time (hardness) for a block by registry name.\n")
	sb.WriteString("// Returns -1 for unbreakable blocks, 0 for instant break, -2 if not found.\n")
	sb.WriteString("func Hardness(name string) float32 {\n")
	sb.WriteString("\tv, ok := blockHardness[name]\n")
	sb.WriteString("\tif !ok { return -2 }\n")
	sb.WriteString("\treturn v\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// RequiresCorrectTool returns whether the block needs the correct tool to mine at full speed.\n")
	sb.WriteString("func RequiresCorrectTool(name string) bool {\n")
	sb.WriteString("\treturn blockRequiresCorrectTool[name]\n")
	sb.WriteString("}\n\n")

	sb.WriteString("var blockHardness = map[string]float32{\n")
	for _, name := range names {
		fmt.Fprintf(&sb, "\t%q: %s,\n", name, formatFloat32(dump.Blocks[name].Hardness))
	}
	sb.WriteString("}\n\n")

	sb.WriteString("// ExplosionResistance returns the resistance of a block without its fluid.\n")
	sb.WriteString("func ExplosionResistance(blockID int32) float32 {\n")
	sb.WriteString("\tif blockID < 0 || int(blockID) >= len(explosionResistance) { return 0 }\n")
	sb.WriteString("\treturn explosionResistance[blockID]\n}\n\n")
	sb.WriteString("var explosionResistance = [...]float32{\n")
	for _, name := range names {
		b := dump.Blocks[name]
		fmt.Fprintf(&sb, "\t%d: %s, // %s\n", b.ProtocolID, formatFloat32(b.ExplosionResistance), name)
	}
	sb.WriteString("}\n\n")

	sb.WriteString("var blockRequiresCorrectTool = map[string]bool{\n")
	for _, name := range names {
		if dump.Blocks[name].RequiresTool {
			fmt.Fprintf(&sb, "\t%q: true,\n", name)
		}
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("block hardness: %d blocks\n", len(names))
}
