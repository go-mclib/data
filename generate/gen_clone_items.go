package main

import (
	"fmt"
	"strings"
)

// generateCloneItems emits BlockState.getCloneItemStack without a block
// entity (as ItemStack.CODEC SNBT) and the keys each block entity type's
// removeComponentsFromTag discards. Blocks whose clone is the same for every
// state are listed per block unless it is the default {count:1,id:"<block>"};
// the others are listed per state, and includeData clones per state where
// they differ from the plain one.
func generateCloneItems(dump *mcdumpBlocks, outPath string) {
	names := sortedKeys(dump.Blocks)
	checkMinCount("block clone items", len(names), 500)

	byBlock := map[int32]string{}
	blockNames := map[int32]string{}
	byState := map[int32]string{}
	withData := map[int32]string{}
	for _, name := range names {
		b := dump.Blocks[name]
		uniform := true
		for _, s := range b.States {
			uniform = uniform && s.CloneItem == b.States[0].CloneItem
			if s.CloneItemWithData != s.CloneItem {
				withData[s.ID] = s.CloneItemWithData
			}
		}
		switch {
		case !uniform:
			for _, s := range b.States {
				byState[s.ID] = s.CloneItem
			}
		case b.States[0].CloneItem != defaultCloneItem(name):
			byBlock[b.ProtocolID] = b.States[0].CloneItem
			blockNames[b.ProtocolID] = name
		}
	}

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))
	sb.WriteString(`// CloneItemStack is BlockState.getCloneItemStack without a block entity
// (BlockBehaviour.getCloneItemStack and its overrides) as ItemStack.CODEC SNBT;
// "" for ItemStack.EMPTY. includeData is the creative pick with block data.
func CloneItemStack(stateID int32, includeData bool) string {
	if includeData {
		if item, ok := cloneItemsWithData[stateID]; ok {
			return item
		}
	}
	if item, ok := cloneItemStates[stateID]; ok {
		return item
	}
	blockID := StateBlockID(stateID)
	if item, ok := cloneItemBlocks[blockID]; ok {
		return item
	}
	return ` + "`{count:1,id:\"` + Name(blockID) + `\"}`" + `
}

// BlockEntityComponentKeys are the saved fields BlockEntity.removeComponentsFromTag
// discards for a block entity type: the data its collected components carry.
func BlockEntityComponentKeys(blockEntityType string) []string {
	return blockEntityComponentKeys[blockEntityType]
}

`)
	sb.WriteString("// cloneItemBlocks lists the uniform clones that differ from {count:1,id:\"<block>\"}.\n")
	sb.WriteString("var cloneItemBlocks = map[int32]string{\n")
	for _, id := range sortedKeys(byBlock) {
		fmt.Fprintf(&sb, "\t%d: %q, // %s\n", id, byBlock[id], blockNames[id])
	}
	sb.WriteString("}\n\n")
	sb.WriteString("// cloneItemStates lists the clones of blocks whose states differ.\n")
	sb.WriteString("var cloneItemStates = map[int32]string{\n")
	for _, id := range sortedKeys(byState) {
		fmt.Fprintf(&sb, "\t%d: %q,\n", id, byState[id])
	}
	sb.WriteString("}\n\n")
	sb.WriteString("// cloneItemsWithData lists the includeData clones that differ from the plain ones.\n")
	sb.WriteString("var cloneItemsWithData = map[int32]string{\n")
	for _, id := range sortedKeys(withData) {
		fmt.Fprintf(&sb, "\t%d: %q,\n", id, withData[id])
	}
	sb.WriteString("}\n\n")
	sb.WriteString("var blockEntityComponentKeys = map[string][]string{\n")
	for _, typeName := range sortedKeys(dump.BlockEntityComponentKeys) {
		keys := dump.BlockEntityComponentKeys[typeName]
		if len(keys) == 0 {
			continue
		}
		quoted := make([]string, len(keys))
		for i, key := range keys {
			quoted[i] = fmt.Sprintf("%q", key)
		}
		fmt.Fprintf(&sb, "\t%q: {%s},\n", typeName, strings.Join(quoted, ", "))
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("block clone items: %d blocks (%d per block, %d states, %d with data)\n", len(names), len(byBlock), len(byState), len(withData))
}

func defaultCloneItem(block string) string {
	return fmt.Sprintf("{count:1,id:%q}", block)
}
