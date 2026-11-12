package registries

import "github.com/go-mclib/nbt"

// RegistryNetworkEntry is one synchronized registry element exactly as vanilla
// sends it in S2CRegistryData to a client that does not know the vanilla pack.
type RegistryNetworkEntry struct {
	ID string // entry identifier, e.g. "minecraft:plains"
	// NBT is the element encoded with its registry's synchronization codec
	// (RegistryDataLoader.SYNCHRONIZED_REGISTRIES), in network format: root
	// tag type followed by its payload, without a name.
	NBT string
}

// Tag decodes the entry's network NBT.
func (e RegistryNetworkEntry) Tag() (nbt.Tag, error) {
	return nbt.DecodeNetwork([]byte(e.NBT))
}
