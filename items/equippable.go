package items

import (
	"slices"
	"strings"

	"github.com/go-mclib/data/registries"
)

// CanBeEquippedBy is Equippable.canBeEquippedBy: no allowed_entities
// means any entity type; otherwise the type must be listed directly or
// through an entity type tag.
func (e *Equippable) CanBeEquippedBy(entityType string) bool {
	if len(e.AllowedEntities) == 0 {
		return true
	}
	for _, allowed := range e.AllowedEntities {
		if tag, tagged := strings.CutPrefix(allowed, "#"); tagged {
			if slices.Contains(registries.TagData["minecraft:entity_type"][tag], entityType) {
				return true
			}
		} else if allowed == entityType {
			return true
		}
	}
	return false
}
