package main

import (
	"fmt"
	"slices"
	"strings"
)

// generateBlockInstruments emits each block's note block instrument
// (BlockBehaviour.Properties.instrument) indexed by block protocol id.
func generateBlockInstruments(dump *mcdumpBlocks, outPath string) {
	names := sortedKeys(dump.Blocks)
	checkMinCount("block instruments", len(names), 500)

	var instruments []string
	byBlock := make([]uint8, len(names))
	for _, name := range names {
		b := dump.Blocks[name]
		if b.Instrument == "" {
			panic("mcdump has no instrument for " + name)
		}
		if int(b.ProtocolID) >= len(byBlock) {
			panic(fmt.Sprintf("block protocol id %d of %s out of range", b.ProtocolID, name))
		}
		index := slices.Index(instruments, b.Instrument)
		if index < 0 {
			index = len(instruments)
			instruments = append(instruments, b.Instrument)
		}
		byBlock[b.ProtocolID] = uint8(index)
	}

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))
	sb.WriteString(`// Instrument is the note block instrument of the state's block
// (BlockStateBase.instrument, NoteBlockInstrument.getSerializedName); "" for
// an unknown state.
func Instrument(stateID int32) string {
	blockID := StateBlockID(stateID)
	if blockID < 0 || int(blockID) >= len(blockInstruments) {
		return ""
	}
	return instrumentNames[blockInstruments[blockID]]
}

`)
	sb.WriteString("var instrumentNames = [...]string{")
	for i, name := range instruments {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprintf(&sb, "%q", name)
	}
	sb.WriteString("}\n\n")
	writeUint8Array(&sb, "blockInstruments", byBlock)

	writeFile(outPath, sb.String())
	fmt.Printf("block instruments: %d blocks, %d instruments\n", len(names), len(instruments))
}
