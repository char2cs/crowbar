package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type HandoffNames interface {
	Names(
		ctx context.Context,
		owner domain.ExtensionID,
		thread domain.ThreadID,
	) bool
}
type handoffNames struct {
	store Store
}

func NewHandoffNames(
	store Store,
) HandoffNames {
	return &handoffNames{store: store}
}

func (h *handoffNames) Names(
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
