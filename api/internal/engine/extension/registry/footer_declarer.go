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
	entry, found := r.enabled(extension.String())
	return found && declaresSlot(entry, slotNewThreadFooter), nil
}

func declaresSlot(
	entry Entry,
	slot string,
) bool {
	return slices.Contains(entry.Contributions.Slots, slot)
}
