package intent

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/retry"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type IntentKeeper struct {
	rows  store.Operations
	clock fact.Clock
}

func NewIntentKeeper(
	rows store.Operations,
	clock fact.Clock,
) *IntentKeeper {
	return &IntentKeeper{rows: rows, clock: clock}
}

func (k *IntentKeeper) Store(
	ctx context.Context,
	id string,
	intent fact.Intent,
) error {
	return StoreIntent(ctx, k.rows, k.clock, id, intent)
}

func (k *IntentKeeper) Load(
	ctx context.Context,
	id string,
) (
	fact.Intent,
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
	return retry.BeginAttempt(ctx, k.rows, k.clock, id)
}

func (k *IntentKeeper) OpenByThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	[]domainoperation.Operation,
	error,
) {
	return query.OpenByThread(ctx, k.rows, thread)
}

func (k *IntentKeeper) Unfinished(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return query.Unfinished(ctx, k.rows)
}

func (k *IntentKeeper) HoldingFolder(
	ctx context.Context,
	folder string,
) (
	*domainoperation.Operation,
	error,
) {
	return query.HoldingFolder(ctx, k.rows, folder)
}

func (k *IntentKeeper) HiddenTargets(
	ctx context.Context,
) (
	[]fact.Subject,
	error,
) {
	return query.HiddenTargets(ctx, k.rows)
}
