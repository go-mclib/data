package entities

import (
	"bytes"
	"cmp"
	"slices"
)

// DefaultMetadata returns an entity type's defined synched data values
// (SynchedEntityData.DataItem.initialValue) in index order, or nil for an
// unknown type. The result is shared; callers must not modify it.
func DefaultMetadata(typeID int32) Metadata {
	if typeID < 0 || int(typeID) >= len(metadataDefaults) {
		return nil
	}
	return metadataDefaults[typeID]
}

// NonDefault returns the entries of m whose value differs from the type's
// defined value, in index order (SynchedEntityData.getNonDefaultValues): what
// ServerEntity.sendPairingData sends when an entity starts being tracked.
func (m Metadata) NonDefault(typeID int32) Metadata {
	defaults := DefaultMetadata(typeID)
	var out Metadata
	for _, entry := range m {
		if i := int(entry.Index); i < len(defaults) && defaults[i].Serializer == entry.Serializer && bytes.Equal(defaults[i].Data, entry.Data) {
			continue
		}
		out = append(out, entry)
	}
	return sortByIndex(out)
}

// Changed returns the entries of m whose value differs from prev, in index
// order: the dirty values SynchedEntityData.packDirty sends after a change.
func (m Metadata) Changed(prev Metadata) Metadata {
	var out Metadata
	for _, entry := range m {
		if i := slices.IndexFunc(prev, func(p MetadataEntry) bool { return p.Index == entry.Index }); i >= 0 &&
			prev[i].Serializer == entry.Serializer && bytes.Equal(prev[i].Data, entry.Data) {
			continue
		}
		out = append(out, entry)
	}
	return sortByIndex(out)
}

func sortByIndex(m Metadata) Metadata {
	slices.SortStableFunc(m, func(a, b MetadataEntry) int { return cmp.Compare(a.Index, b.Index) })
	return m
}
