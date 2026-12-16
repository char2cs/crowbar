package structure

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type Retryer struct {
	folders    RetryFolders
	snapshots  RetrySnapshots
	attempts   RetryAttempts
	settler    RetrySettler
	extensions RetryExtensions
	creates    RetryCreates
}

func NewRetryer(
	folders RetryFolders,
	snapshots RetrySnapshots,
	attempts RetryAttempts,
	settler RetrySettler,
	extensions RetryExtensions,
	creates RetryCreates,
) *Retryer {
	return &Retryer{
		folders:    folders,
		snapshots:  snapshots,
		attempts:   attempts,
		settler:    settler,
		extensions: extensions,
		creates:    creates,
	}
}

func (r *Retryer) Retry(
	ctx context.Context,
	space string,
	id string,
) error {
	held, err := r.folders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("structure: retry folder %s: tree: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if !found {
		return fmt.Errorf("structure: retry folder %s: %w", id, problem.ErrNotFound)
	}
	if err = r.requireRetryable(stored); err != nil {
		return fmt.Errorf("structure: retry folder %s: %w", id, err)
	}
	operations, err := r.snapshots.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("structure: retry folder %s: operations: %w", id, err)
	}
	if openCreation(operations, stored.ForThread()) {
		return r.retryCreation(ctx, stored)
	}
	if attemptRunning(operations, id) {
		return nil
	}
	return r.rerun(ctx, space, stored, operations)
}

func (r *Retryer) requireRetryable(
	stored domainfolder.Folder,
) error {
	failed := stored.State.Kind == domainfolder.StateFailed
	if stored.Owner().IsUser() || !failed {
		return ErrRetryNotOffered
	}
	return requireOwnerOn(r.extensions, stored)
}

func (r *Retryer) retryCreation(
	ctx context.Context,
	stored domainfolder.Folder,
) error {
	if err := r.creates.Retry(ctx, stored.ForThread()); err != nil {
		return fmt.Errorf("structure: retry folder %s: thread %s: %w", stored.ID, stored.ForThread(), err)
	}
	return nil
}

func (r *Retryer) rerun(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
	operations []domainoperation.Operation,
) error {
	owner := ownerOf(stored)
	action, declared := r.extensions.RetryAction(owner)
	if !declared {
		return fmt.Errorf("structure: retry folder %s: %w", stored.ID, ErrRetryNotOffered)
	}
	call := folderCall(ctx, space, stored)
	call.RetryOf = extension.FolderKey(stored.OwnerKey)
	failed, found := failedFor(operations, stored.ID)
	if !found {
		return invokeRetry(ctx, r.extensions, owner, action, domain.UserOrigin(), call)
	}
	return r.rerunOperation(ctx, owner, action, failed, call)
}

func (r *Retryer) rerunOperation(
	ctx context.Context,
	owner domain.ExtensionID,
	action string,
	failed domainoperation.Operation,
	call extension.CallContext,
) error {
	key, err := r.attempts.BeginAttempt(ctx, failed.ID)
	if err != nil {
		return fmt.Errorf("structure: retry operation %s: begin attempt: %w", failed.ID, err)
	}
	call.IdempotencyKey = key
	call.RetryState = failed.RetryState
	call.Operation = failed.ID
	if err = invokeRetry(ctx, r.extensions, owner, action, failed.Origin, call); err != nil {
		return r.settle(ctx, failed.ID, err)
	}
	return r.settle(ctx, failed.ID, nil)
}

func invokeRetry(
	ctx context.Context,
	extensions RetryExtensions,
	owner domain.ExtensionID,
	action string,
	origin domain.Origin,
	call extension.CallContext,
) error {
	if _, err := extensions.Action(ctx, owner, action, origin, call, "{}"); err != nil {
		return fmt.Errorf("structure: retry %s %s: %w", owner, action, err)
	}
	return nil
}

func (r *Retryer) settle(
	ctx context.Context,
	operation string,
	cause error,
) error {
	if cause == nil {
		if _, err := r.settler.Finish(ctx, operation); err != nil {
			return fmt.Errorf("structure: finish operation %s: %w", operation, err)
		}
		return nil
	}
	if _, err := r.settler.Fail(ctx, operation, cause); err != nil {
		return fmt.Errorf("%w (and failing operation %s: %w)", cause, operation, err)
	}
	return cause
}
