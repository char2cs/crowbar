package reprovisioning

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type reprovision struct {
	reader  Reader
	roster  Roster
	retry   Retry
	folders Folders
}

func New(
	reader Reader,
	roster Roster,
	retry Retry,
	folders Folders,
) Reprovisioner {
	return &reprovision{reader: reader, roster: roster, retry: retry, folders: folders}
}

func (r *reprovision) Retry(
	ctx context.Context,
	subject thread.ID,
) error {
	id := subject.String()
	op, err := r.reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if op == nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, problem.ErrNotFound)
	}
	req, err := request.Of(*op)
	if err != nil {
		return err
	}
	who, err := r.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if _, err = r.retry.Run(ctx, input.Retry{Thread: id, Owner: who.Owner, Declared: who.Declared}); err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	return nil
}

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
