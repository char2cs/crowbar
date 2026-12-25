package failure

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type fail struct {
	threads    Threads
	operations Operations
	folders    Folders
	progress   Progress
	attempts   input.Attempts
}

func New(
	threads Threads,
	operations Operations,
	folders Folders,
	progress Progress,
	attempts input.Attempts,
) Failer {
	return &fail{threads: threads, operations: operations, folders: folders, progress: progress, attempts: attempts}
}

func (f *fail) Run(
	ctx context.Context,
	id string,
	attempt int,
	cause error,
) error {
	entered := false
	err := f.attempts.During(ctx, id, attempt, func() error {
		entered = true
		return f.record(ctx, id, cause)
	})
	if !entered && errors.Is(err, problem.ErrConflict) {
		return nil
	}
	return err
}

func (f *fail) record(
	ctx context.Context,
	id string,
	cause error,
) error {
	failed, err := f.threads.Fail(ctx, id, problem.Of(cause).Message)
	if err != nil {
		return fmt.Errorf("newthread: fail %s: thread: %w", id, err)
	}
	noted := f.noteSetup(ctx, failed.SpaceID, id)
	_, err = f.operations.Fail(ctx, id, cause)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return errors.Join(noted, fmt.Errorf("newthread: fail %s: operation: %w", id, err))
	}
	return noted
}

func (f *fail) noteSetup(
	ctx context.Context,
	space string,
	id string,
) error {
	snapshot, err := f.folders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("newthread: fail %s: tree: %w", id, err)
	}
	state, owned := setupOf(snapshot.Tree, thread.ID(id))
	if !owned {
		return nil
	}
	_, err = f.progress.Progress(ctx, id, request.SetupItem(state))
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: fail %s: setup: %w", id, err)
	}
	return nil
}

func setupOf(
	layout tree.Tree,
	id thread.ID,
) (
	state domainoperation.State,
	owned bool,
) {
	for _, held := range layout.Folders() {
		if held.ForThread() != id {
			continue
		}
		if held.State.Kind == domainfolder.StateFailed {
			return domainoperation.Failed, true
		}
		state, owned = domainoperation.Succeeded, true
	}
	return state, owned
}
