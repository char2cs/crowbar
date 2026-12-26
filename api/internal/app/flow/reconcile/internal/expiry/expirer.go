package expiry

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type expirer struct {
	operations Operations
	folders    Folders
	threads    Threads
	spaces     Spaces
	failer     interface {
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	}
}

func New(
	operations Operations,
	folders Folders,
	threads Threads,
	spaces Spaces,
	failer interface {
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	},
) port.LapseExpiry {
	return &expirer{operations: operations, folders: folders, threads: threads, spaces: spaces, failer: failer}
}

func (e *expirer) Get(
	ctx context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return e.threads.Get(ctx, id)
}

func (e *expirer) Expire(
	ctx context.Context,
	fact event.Fact,
) error {
	err := e.operations.Settle(ctx, fact.Target, func(op domainoperation.Operation) error {
		if !stopped(op) {
			return nil
		}
		return e.settle(ctx, op)
	})
	if err != nil {
		return fmt.Errorf("reconcile: stopped %s: %w", fact.Target, err)
	}
	return nil
}

func (e *expirer) Sweep(
	ctx context.Context,
) error {
	spaces, err := e.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: stopped: list spaces: %w", err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, e.sweepSpace(ctx, held.ID))
	}
	return errors.Join(failures...)
}

func (e *expirer) sweepSpace(
	ctx context.Context,
	space string,
) error {
	snapshot, err := e.folders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("reconcile: stopped: read tree of %s: %w", space, err)
	}
	var failures []error
	for _, held := range snapshot.Tree.Folders() {
		if held.State.Kind == domainfolder.StateBusy {
			failures = append(failures, e.settleFailed(ctx, held.State.Operation))
		}
	}
	return errors.Join(failures...)
}

func (e *expirer) settleFailed(
	ctx context.Context,
	id string,
) error {
	err := e.operations.Settle(ctx, id, func(op domainoperation.Operation) error {
		if op.State != domainoperation.Failed {
			return nil
		}
		return e.settle(ctx, op)
	})
	if err != nil {
		return fmt.Errorf("reconcile: stopped %s: %w", id, err)
	}
	return nil
}

func (e *expirer) settle(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	layout, busy, err := e.busyOf(ctx, op)
	if err != nil {
		return err
	}
	reason := reasonOf(op)
	var threadErr error
	if creationLapsed(op) || waits(layout, op.Thread, busy) {
		threadErr = e.failThread(ctx, op, reason)
	}
	if threadErr != nil && op.State == domainoperation.Failed {
		return threadErr
	}
	return errors.Join(threadErr, e.failFolders(ctx, op, busy, reason))
}

func (e *expirer) busyOf(
	ctx context.Context,
	op domainoperation.Operation,
) (
	layout tree.Tree,
	busy []domainfolder.Folder,
	err error,
) {
	if op.Space == "" {
		return tree.Tree{}, nil, nil
	}
	snapshot, err := e.folders.Tree(ctx, op.Space)
	if err != nil {
		return tree.Tree{}, nil, fmt.Errorf("reconcile: stopped %s: read tree: %w", op.ID, err)
	}
	for _, held := range snapshot.Tree.Folders() {
		if busyOn(held, op.ID) {
			busy = append(busy, held)
		}
	}
	return snapshot.Tree, busy, nil
}

func (e *expirer) failFolders(
	ctx context.Context,
	op domainoperation.Operation,
	busy []domainfolder.Folder,
	reason string,
) error {
	var failures []error
	for _, held := range busy {
		if _, err := e.folders.Upsert(ctx, failedUpsert(held, reason)); err != nil {
			failures = append(failures, fmt.Errorf("reconcile: stopped %s: fail folder %s: %w", op.ID, held.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (e *expirer) failThread(
	ctx context.Context,
	op domainoperation.Operation,
	reason string,
) error {
	if op.Thread == "" {
		return nil
	}
	held, err := e.threads.Get(ctx, op.Thread.String())
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: stopped %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	if held.State != thread.PendingState {
		return nil
	}
	if _, err := e.failer.Fail(ctx, op.Thread.String(), reason); err != nil {
		return fmt.Errorf("reconcile: stopped %s: fail thread %s: %w", op.ID, op.Thread, err)
	}
	return nil
}

func reasonOf(
	op domainoperation.Operation,
) string {
	if op.Error == nil {
		return scope.RestartReason
	}
	return op.Error.Message
}

func stopped(
	op domainoperation.Operation,
) bool {
	return op.State == domainoperation.Lapsed || op.State == domainoperation.Failed
}

func creationLapsed(
	op domainoperation.Operation,
) bool {
	return op.State == domainoperation.Lapsed && op.Kind == domainoperation.ThreadCreate
}

func waits(
	layout tree.Tree,
	subject thread.ID,
	busy []domainfolder.Folder,
) bool {
	at, placed := layout.Placement(subject)
	return slices.ContainsFunc(busy, func(held domainfolder.Folder) bool {
		return held.ForThread() == subject || (placed && at.Folder == held.ID)
	})
}

func busyOn(
	held domainfolder.Folder,
	operation string,
) bool {
	return held.State.Kind == domainfolder.StateBusy && held.State.Operation == operation
}

func failedUpsert(
	held domainfolder.Folder,
	reason string,
) folder.Upsert {
	state := domainfolder.Failed(reason)
	state.Operation = held.State.Operation
	return folder.Upsert{
		Space:       held.Space,
		Owner:       held.Owner(),
		Key:         held.OwnerKey,
		ID:          held.ID,
		ExpectedRev: held.Rev,
		Spec: folder.Spec{
			Parent: held.Parent,
			Path:   held.Path,
			Style:  held.Style,
			State:  state,
		},
	}
}
