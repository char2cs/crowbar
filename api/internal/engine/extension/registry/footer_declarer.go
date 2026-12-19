package registry

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const slotNewThreadFooter = "new-thread.footer"

func (r *Registry) DeclaresFooter(
	_ context.Context,
	extension extension.ID,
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
