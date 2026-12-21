package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	owner extension.ID,
	threadID thread.ID,
) bool {
	kept, err := h.store.Read(ctx, owner)
	if err != nil {
		return false
	}
	_, named := kept[threadID.String()]
	return named
}
