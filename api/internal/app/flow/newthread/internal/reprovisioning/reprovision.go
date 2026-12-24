package reprovisioning

import (
	"context"
	"encoding/json"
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
	if fact.Name != event.FolderChanged && fact.Name != event.FolderDeleted {
		return "", false, nil
	}
	snapshot, err := r.folders.Tree(ctx, fact.Space)
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	subject, err = subjectOf(snapshot.Tree, fact)
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	if !allReady(snapshot.Tree, subject) {
		return "", false, nil
	}
	op, err := r.reader.Get(ctx, subject.String())
	if err != nil {
		return "", false, fmt.Errorf("newthread: recovered %s: %w", fact.Target, err)
	}
	if op == nil || !op.State.Retryable() {
		return "", false, nil
	}
	return subject, request.SetupFailed(*op), nil
}

func subjectOf(
	layout tree.Tree,
	fact event.Fact,
) (
	subject thread.ID,
	err error,
) {
	if fact.Name == event.FolderChanged {
		held, _ := layout.Folder(fact.Target)
		return held.ForThread(), nil
	}
	var removed struct {
		ForThread thread.ID `json:"forThread"`
	}
	if err = json.Unmarshal(fact.Payload, &removed); err != nil {
		return "", fmt.Errorf("removed folder: %w", err)
	}
	_, placed := layout.Placement(removed.ForThread)
	holds := slices.ContainsFunc(layout.Folders(), func(held domainfolder.Folder) bool {
		return held.ForThread() == removed.ForThread
	})
	if !placed || !holds {
		return "", nil
	}
	return removed.ForThread, nil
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
