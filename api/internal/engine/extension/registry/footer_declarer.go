package registry

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const slotNewThreadFooter = "new-thread.footer"

func (r *Registry) DeclaresFooter(
	_ context.Context,
	extension domain.ExtensionID,
) (
	declared bool,
	err error,
) {
	for _, entry := range r.catalog.Snapshot().Entries {
		if entry.ID == extension.String() {
			return slices.Contains(entry.Contributions.Slots, slotNewThreadFooter), nil
		}
	}
	return false, nil
}
