package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const pendingState = "pending"

func (r *Reconcile) applyLapse(
	ctx context.Context,
	fact event.Fact,
) error {
	var payload lapsePayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return fmt.Errorf("reconcile: lapse %s: payload: %w", fact.Target, err)
	}
	op, err := r.lapseOperations.Get(ctx, fact.Target)
	if err != nil {
		return fmt.Errorf("reconcile: lapse %s: read operation: %w", fact.Target, err)
	}
	if op == nil || op.State != domainoperation.Lapsed {
		return nil
	}
	return errors.Join(
		r.failFolder(ctx, *op, payload.Reason),
		r.failThread(ctx, *op, payload.Reason),
	)
}

func (r *Reconcile) failFolder(
	ctx context.Context,
	op domainoperation.Operation,
	reason string,
) error {
	if op.Folder == "" {
		return nil
	}
	snapshot, err := r.lapseFolders.Tree(ctx, op.Space)
	if err != nil {
		return fmt.Errorf("reconcile: lapse %s: read tree: %w", op.ID, err)
	}
	held, found := busyFolder(snapshot.Tree.Folders(), op.ID)
	if !found {
		return nil
	}
	if _, err := r.lapseFolders.Upsert(ctx, failedUpsert(held, reason)); err != nil {
		return fmt.Errorf("reconcile: lapse %s: fail folder %s: %w", op.ID, held.ID, err)
	}
	return nil
}

func (r *Reconcile) failThread(
	ctx context.Context,
	op domainoperation.Operation,
	reason string,
) error {
	if op.Thread == "" {
		return nil
	}
	held, err := r.lapseThreads.Get(ctx, op.Thread.String())
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: lapse %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	if held.State != pendingState {
		return nil
	}
	if _, err := r.lapseThreads.Fail(ctx, op.Thread.String(), reason); err != nil {
		return fmt.Errorf("reconcile: lapse %s: fail thread %s: %w", op.ID, op.Thread, err)
	}
	return nil
}

func busyFolder(
	folders []domainfolder.Folder,
	operation string,
) (
	held domainfolder.Folder,
	found bool,
) {
	for _, candidate := range folders {
		if busyOn(candidate, operation) {
			return candidate, true
		}
	}
	return domainfolder.Folder{}, false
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
) folder.OwnerUpsert {
	return folder.OwnerUpsert{
		Space:       held.Space,
		Owner:       held.Owner(),
		Key:         held.OwnerKey,
		ID:          held.ID,
		ExpectedRev: held.Rev,
		Spec: folder.OwnerSpec{
			Parent: held.Parent,
			Path:   held.Path,
			Style:  held.Style,
			State:  domainfolder.Failed(reason),
		},
	}
}
