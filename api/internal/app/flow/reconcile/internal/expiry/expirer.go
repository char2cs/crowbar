package expiry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type expirer struct {
	operations Operations
	folders    Folders
	threads    Threads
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
	return &expirer{operations: operations, folders: folders, threads: threads, failer: failer}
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
	var payload Payload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return fmt.Errorf("reconcile: lapse %s: payload: %w", fact.Target, err)
	}
	op, err := e.operations.Get(ctx, fact.Target)
	if err != nil {
		return fmt.Errorf("reconcile: lapse %s: read operation: %w", fact.Target, err)
	}
	if op == nil || op.State != domainoperation.Lapsed {
		return nil
	}
	return errors.Join(
		e.failFolder(ctx, *op, payload.Reason),
		e.failThread(ctx, *op, payload.Reason),
	)
}

func (e *expirer) failFolder(
	ctx context.Context,
	op domainoperation.Operation,
	reason string,
) error {
	if op.Space == "" {
		return nil
	}
	snapshot, err := e.folders.Tree(ctx, op.Space)
	if err != nil {
		return fmt.Errorf("reconcile: lapse %s: read tree: %w", op.ID, err)
	}
	var failures []error
	for _, held := range snapshot.Tree.Folders() {
		if !busyOn(held, op.ID) {
			continue
		}
		if _, err := e.folders.Upsert(ctx, failedUpsert(held, reason)); err != nil {
			failures = append(failures, fmt.Errorf("reconcile: lapse %s: fail folder %s: %w", op.ID, held.ID, err))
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
		return fmt.Errorf("reconcile: lapse %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	if held.State != scope.PendingState {
		return nil
	}
	if _, err := e.failer.Fail(ctx, op.Thread.String(), reason); err != nil {
		return fmt.Errorf("reconcile: lapse %s: fail thread %s: %w", op.ID, op.Thread, err)
	}
	return nil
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
