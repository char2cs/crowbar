package retrial

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type resumer struct {
	folders    port.RetryFolders
	operations port.RetryOperations
	attempts   port.RetryAttempts
	settler    port.RetrySettler
	runner     port.RetryRunner
	threads    port.RetryThreads

	mu sync.Mutex
}

func New(
	folders port.RetryFolders,
	operations port.RetryOperations,
	attempts port.RetryAttempts,
	settler port.RetrySettler,
	runner port.RetryRunner,
	threads port.RetryThreads,
) Retry {
	return &resumer{
		folders:    folders,
		operations: operations,
		attempts:   attempts,
		settler:    settler,
		runner:     runner,
		threads:    threads,
	}
}

func (r *resumer) Run(
	ctx context.Context,
	space string,
	id string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	held, err := r.failed(ctx, space, id)
	if err != nil {
		return err
	}
	operations, err := r.operations.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: retry %s: list operations: %w", id, err)
	}
	if own, waiting := waitingThread(operations, held); waiting {
		return r.retryThread(ctx, held, own)
	}
	last, err := latestAttempt(operations, held)
	if err != nil {
		return fmt.Errorf("reconcile: retry %s: %w", id, err)
	}
	if last == nil {
		return r.runner.Run(ctx, owned.Task{Folder: held, Origin: event.UserOrigin()})
	}
	return r.attempt(ctx, held, *last)
}

func (r *resumer) retryThread(
	ctx context.Context,
	held domainfolder.Folder,
	id domainthread.ID,
) error {
	if err := r.threads.Retry(ctx, id); err != nil {
		return fmt.Errorf("reconcile: retry %s: thread %s: %w", held.ID, id, err)
	}
	return nil
}

func waitingThread(
	operations []domainoperation.Operation,
	held domainfolder.Folder,
) (
	id domainthread.ID,
	waiting bool,
) {
	id = held.ForThread()
	if id == "" {
		return "", false
	}
	waiting = slices.ContainsFunc(operations, func(op domainoperation.Operation) bool {
		return op.Thread == id && holdsThread(op)
	})
	return id, waiting
}

func (r *resumer) failed(
	ctx context.Context,
	space string,
	id string,
) (
	held domainfolder.Folder,
	err error,
) {
	snapshot, err := r.folders.Tree(ctx, space)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("reconcile: retry %s: read tree: %w", id, err)
	}
	held, found := snapshot.Tree.Folder(id)
	if !found {
		return domainfolder.Folder{}, fmt.Errorf("reconcile: retry %s: no such folder: %w", id, problem.ErrNotFound)
	}
	if held.Owner().IsUser() || held.State.Kind != domainfolder.StateFailed {
		return domainfolder.Folder{}, fmt.Errorf("reconcile: retry %s: %w", id, ErrRetryNotFailed)
	}
	return held, nil
}

func (r *resumer) attempt(
	ctx context.Context,
	held domainfolder.Folder,
	last domainoperation.Operation,
) error {
	key, err := r.attempts.BeginAttempt(ctx, last.ID)
	if err != nil {
		return fmt.Errorf("reconcile: retry %s: begin attempt: %w", held.ID, err)
	}
	run := owned.Task{Operation: last, Folder: held, Origin: last.Origin, Key: key, State: last.RetryState}
	if runErr := r.runner.Run(ctx, run); runErr != nil {
		_, failErr := r.settler.Fail(ctx, last.ID, runErr)
		return errors.Join(fmt.Errorf("reconcile: retry %s: %w", held.ID, runErr), unlessEnded(failErr))
	}
	_, err = r.settler.Finish(ctx, last.ID)
	if err = unlessEnded(err); err != nil {
		return fmt.Errorf("reconcile: retry %s: finish: %w", held.ID, err)
	}
	return nil
}

func latestAttempt(
	operations []domainoperation.Operation,
	held domainfolder.Folder,
) (
	latest *domainoperation.Operation,
	err error,
) {
	own := slices.DeleteFunc(slices.Clone(operations), func(op domainoperation.Operation) bool {
		return !names(op, held)
	})
	own = slices.DeleteFunc(own, func(op domainoperation.Operation) bool {
		return op.Kind == domainoperation.ThreadCreate
	})
	if len(own) == 0 {
		return nil, nil
	}
	last := slices.MaxFunc(own, byUpdate)
	if err = refusalFor(last); err != nil || !last.State.Retryable() {
		return nil, err
	}
	return &last, nil
}

func byUpdate(
	a domainoperation.Operation,
	b domainoperation.Operation,
) int {
	return a.UpdatedAt.Compare(b.UpdatedAt)
}

func holdsThread(
	op domainoperation.Operation,
) bool {
	open := op.State.Open() || op.State.Retryable()
	return op.Kind == domainoperation.ThreadCreate && open
}

func names(
	op domainoperation.Operation,
	held domainfolder.Folder,
) bool {
	onThread := held.ForThread() != "" && op.Thread == held.ForThread()
	return op.Folder == held.ID || onThread
}

func refusalFor(
	op domainoperation.Operation,
) error {
	switch {
	case scope.IsRemoval(op):
		return ErrRetryRemoval
	case op.State == domainoperation.Cancelled:
		return ErrRetryCancelled
	case op.State.Open():
		return ErrRetryRunning
	default:
		return nil
	}
}

func unlessEnded(
	err error,
) error {
	if errors.Is(err, problem.ErrConflict) {
		return nil
	}
	return err
}
