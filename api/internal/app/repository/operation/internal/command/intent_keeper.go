package command

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type IntentKeeper struct {
	rows  store.Operations
	clock Clock
}

func NewIntentKeeper(
	rows store.Operations,
	clock Clock,
) *IntentKeeper {
	return &IntentKeeper{rows: rows, clock: clock}
}

func (k *IntentKeeper) Store(
	ctx context.Context,
	id string,
	intent Intent,
) error {
	return StoreIntent(ctx, k.rows, k.clock, id, intent)
}

func (k *IntentKeeper) Load(
	ctx context.Context,
	id string,
) (
	Intent,
	error,
) {
	return LoadIntent(ctx, k.rows, id)
}

func (k *IntentKeeper) SaveState(
	ctx context.Context,
	id string,
	state json.RawMessage,
) error {
	return SaveState(ctx, k.rows, k.clock, id, state)
}

func (k *IntentKeeper) State(
	ctx context.Context,
	id string,
) (
	json.RawMessage,
	error,
) {
	return ReadState(ctx, k.rows, id)
}

func (k *IntentKeeper) BeginAttempt(
	ctx context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	return BeginAttempt(ctx, k.rows, k.clock, id)
}

func (k *IntentKeeper) OpenByThread(
	ctx context.Context,
	thread thread.ID,
) (
	[]domainoperation.Operation,
	error,
) {
	return OpenByThread(ctx, k.rows, thread)
}

func (k *IntentKeeper) Unfinished(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return Unfinished(ctx, k.rows)
}

func (k *IntentKeeper) HoldingFolder(
	ctx context.Context,
	folder string,
) (
	*domainoperation.Operation,
	error,
) {
	return HoldingFolder(ctx, k.rows, folder)
}

func (k *IntentKeeper) HiddenTargets(
	ctx context.Context,
) (
	[]Subject,
	error,
) {
	return HiddenTargets(ctx, k.rows)
}
