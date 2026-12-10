package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type HandoffNames struct {
	store *MigrationStore
}

func NewHandoffNames(
	store *MigrationStore,
) *HandoffNames {
	return &HandoffNames{store: store}
}

func (h *HandoffNames) Names(
	ctx context.Context,
	owner domain.ExtensionID,
	thread domain.ThreadID,
) bool {
	kept, err := h.store.Read(ctx, owner)
	if err != nil {
		return false
	}
	_, named := kept[thread.String()]
	return named
}
