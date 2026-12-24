package reprovisioning

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	snapshot, err := r.folders.Tree(ctx, fact.Space)
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	held, found := snapshot.Tree.Folder(fact.Target)
	if !found || !allReady(snapshot.Tree, held.ForThread()) {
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

func allReady(
	layout tree.Tree,
	owner thread.ID,
) bool {
	if owner == "" {
		return false
	}
	return !slices.ContainsFunc(layout.Folders(), func(held domainfolder.Folder) bool {
		return held.ForThread() == owner && held.State.Kind != domainfolder.StateReady
	})
}
