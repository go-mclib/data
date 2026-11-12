package main

import (
	"fmt"
	"slices"
	"strings"
)

// mcdumpNetworkRegistry is one entry of mcdump/registry_network.json: a
// synchronized registry, in RegistryDataLoader.SYNCHRONIZED_REGISTRIES order,
// with its elements in registry id order.
type mcdumpNetworkRegistry struct {
	Registry string `json:"registry"`
	Entries  []struct {
		ID  string `json:"id"`
		NBT []byte `json:"nbt"` // base64 network NBT (NbtIo.writeAnyTag)
	} `json:"entries"`
}

// generateRegistryNetwork embeds every synchronized registry element as the
// network NBT vanilla puts into S2CRegistryData. The dumped entry order must
// equal the datapack order SynchronizedEntries assigns protocol IDs from.
func generateRegistryNetwork(dump []mcdumpNetworkRegistry, synchronized map[string][]datapackEntry, outPath string) {
	var sb strings.Builder
	sb.WriteString(generatedFileHeader("registries"))
	sb.WriteString("// SynchronizedRegistryNetworkData contains every synchronized registry's\n")
	sb.WriteString("// elements in protocol ID order, encoded like vanilla's S2CRegistryData\n")
	sb.WriteString("// for a client without the vanilla pack (dumped from the game by mcdump).\n")
	sb.WriteString("var SynchronizedRegistryNetworkData = map[string][]RegistryNetworkEntry{\n")
	for _, reg := range dump {
		dumped := make([]string, len(reg.Entries))
		for i, entry := range reg.Entries {
			dumped[i] = entry.ID
		}
		datapack := make([]string, len(synchronized[reg.Registry]))
		for i, entry := range synchronized[reg.Registry] {
			datapack[i] = entry.ID
		}
		if !slices.Equal(dumped, datapack) {
			panic(fmt.Sprintf("registry %s: dumped entries %v differ from datapack entries %v", reg.Registry, dumped, datapack))
		}

		fmt.Fprintf(&sb, "\t%q: {\n", reg.Registry)
		for _, entry := range reg.Entries {
			fmt.Fprintf(&sb, "\t\t{ID: %q, NBT: %q},\n", entry.ID, entry.NBT)
		}
		sb.WriteString("\t},\n")
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
}
