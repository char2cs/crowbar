package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Footers(
	_ context.Context,
) (
	footers []extension.ID,
	err error,
) {
	for _, entry := range r.catalog.Snapshot().Entries {
		if declaresSlot(entry, slotNewThreadFooter) {
			footers = append(footers, extension.ID(entry.ID))
		}
	}
	return footers, nil
}

func (r *Registry) enabled(
	id string,
) (
	held Entry,
	found bool,
) {
	for _, entry := range r.catalog.Snapshot().Entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return held, false
}
