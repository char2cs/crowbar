package reprovisioning

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (r *reprovision) Recovered(
	ctx context.Context,
	fact event.Fact,
) (
	subject thread.ID,
	recovered bool,
	err error,
) {
	if fact.Name != event.FolderChanged {
		return "", false, nil
	}
	held, found, err := r.folders.Folder(ctx, fact.Space, fact.Target)
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	ready := found && held.State.Kind == domainfolder.StateReady
	if !ready || held.ForThread() == "" {
		return "", false, nil
	}
	op, err := r.reader.Get(ctx, held.ForThread().String())
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	if op == nil || !op.State.Retryable() {
		return "", false, nil
	}
	return held.ForThread(), request.SetupFailed(*op), nil
}
