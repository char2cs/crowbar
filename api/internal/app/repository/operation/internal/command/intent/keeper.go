package intent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Keeper struct {
	rows  store.Operations
	clock fact.Clock
	gate  chan struct{}
}

func New(
	rows store.Operations,
	clock fact.Clock,
) *Keeper {
	return &Keeper{rows: rows, clock: clock, gate: make(chan struct{}, 1)}
}

func (k *Keeper) Store(
	ctx context.Context,
	id string,
	intent fact.Intent,
) error {
	return StoreIntent(ctx, k.rows, k.clock, id, intent)
}

func (k *Keeper) Load(
	ctx context.Context,
	id string,
) (
	fact.Intent,
	error,
) {
	return LoadIntent(ctx, k.rows, id)
}

func (k *Keeper) SaveState(
	ctx context.Context,
	id string,
	state json.RawMessage,
) error {
	return SaveState(ctx, k.rows, k.clock, id, state)
}

func (k *Keeper) State(
	ctx context.Context,
	id string,
) (
	json.RawMessage,
	error,
) {
	return ReadState(ctx, k.rows, id)
}

func (k *Keeper) BeginAttempt(
	ctx context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	release, err := k.hold(ctx)
	if err != nil {
		return "", fmt.Errorf("repository/operation: attempt %s: %w", id, err)
	}
	defer release()
	return BeginAttempt(ctx, k.rows, k.clock, id)
}

func (k *Keeper) OpenByThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	[]domainoperation.Operation,
	error,
) {
	return query.OpenByThread(ctx, k.rows, thread)
}

func (k *Keeper) Unfinished(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return query.Unfinished(ctx, k.rows)
}

func (k *Keeper) HoldingFolder(
	ctx context.Context,
	folder string,
) (
	*domainoperation.Operation,
	error,
) {
	return query.HoldingFolder(ctx, k.rows, folder)
}

func (k *Keeper) HiddenTargets(
	ctx context.Context,
) (
	[]fact.Subject,
	error,
) {
	return query.HiddenTargets(ctx, k.rows)
}
