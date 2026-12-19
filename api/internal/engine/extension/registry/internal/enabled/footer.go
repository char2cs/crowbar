package enabled

import (
	"context"
	"slices"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

const slotNewThreadFooter = "new-thread.footer"

func (e *Contributions) DeclaresFooter(
	_ context.Context,
	extension domainextension.ID,
) (
	declared bool,
	err error,
) {
	entry, found := e.find(extension.String())
	return found && declaresSlot(entry, slotNewThreadFooter), nil
}

func declaresSlot(
	entry contribution.Entry,
	slot string,
) bool {
	return slices.Contains(entry.Contributions.Slots, slot)
}

func (e *Contributions) Footers(
	_ context.Context,
) (
	footers []domainextension.ID,
	err error,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		if declaresSlot(entry, slotNewThreadFooter) {
			footers = append(footers, domainextension.ID(entry.ID))
		}
	}
	return footers, nil
}
