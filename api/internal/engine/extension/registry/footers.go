package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (r *Registry) Footers(
	_ context.Context,
) (
	footers []domain.ExtensionID,
	err error,
) {
	for _, entry := range r.catalog.Snapshot().Entries {
		if declaresSlot(entry, slotNewThreadFooter) {
			footers = append(footers, domain.ExtensionID(entry.ID))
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
