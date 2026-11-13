package main

import (
	"fmt"
	"strings"
)

// generateBlockSounds emits each block state's SoundType
// (BlockState.getSoundType) indexed by block-state id.
func generateBlockSounds(dump *mcdumpBlocks, outPath string) {
	checkMinCount("block sound types", len(dump.SoundTypes), 50)
	if len(dump.SoundTypes) > 256 {
		panic(fmt.Sprintf("%d block sound types do not fit a uint8 index", len(dump.SoundTypes)))
	}
	var byState []uint8
	for _, name := range sortedKeys(dump.Blocks) {
		for _, s := range dump.Blocks[name].States {
			for int(s.ID) >= len(byState) {
				byState = append(byState, 0)
			}
			byState[s.ID] = uint8(s.SoundType)
		}
	}

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("blocks"))
	sb.WriteString(`// SoundType is net.minecraft.world.level.block.SoundType: a block's
// volume, pitch and sound events.
type SoundType struct {
	Volume, Pitch                 float32
	Break, Step, Place, Hit, Fall string
}

// SoundTypeOf is BlockState.getSoundType; the zero SoundType for an unknown
// state.
func SoundTypeOf(stateID int32) SoundType {
	if stateID < 0 || int(stateID) >= len(stateSoundTypes) {
		return SoundType{}
	}
	return soundTypes[stateSoundTypes[stateID]]
}

`)
	sb.WriteString("var soundTypes = [...]SoundType{\n")
	for _, t := range dump.SoundTypes {
		if len(t) != 7 {
			panic(fmt.Sprintf("malformed sound type %v", t))
		}
		fmt.Fprintf(&sb, "\t{%s, %s, %q, %q, %q, %q, %q},\n",
			formatFloat32(t[0].(float64)), formatFloat32(t[1].(float64)), t[2], t[3], t[4], t[5], t[6])
	}
	sb.WriteString("}\n\n")
	writeUint8Array(&sb, "stateSoundTypes", byState)

	writeFile(outPath, sb.String())
	fmt.Printf("block sounds: %d states, %d sound types\n", len(byState), len(dump.SoundTypes))
}
