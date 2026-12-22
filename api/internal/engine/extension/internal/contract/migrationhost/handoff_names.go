package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
)

type handoffNames struct {
	store HandoffStore
}

func NewNames(
	store HandoffStore,
) threadport.ThreadsHandoffs {
	return &handoffNames{store: store}
}

func (h *handoffNames) Names(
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
