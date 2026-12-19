package intent

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Keeper interface {
	Store(
		ctx context.Context,
		id string,
		intent fact.Intent,
	) error
	Load(
		ctx context.Context,
		id string,
	) (
		fact.Intent,
		error,
	)
	SaveState(
		ctx context.Context,
		id string,
		state json.RawMessage,
	) error
	State(
		ctx context.Context,
		id string,
	) (
		json.RawMessage,
		error,
	)
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		idempotency.Key,
		error,
	)
	OpenByThread(
		ctx context.Context,
		thread domainthread.ID,
	) (
		[]domainoperation.Operation,
		error,
	)
	Unfinished(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
	HoldingFolder(
		ctx context.Context,
		folder string,
	) (
		*domainoperation.Operation,
		error,
	)
	HiddenTargets(
		ctx context.Context,
	) (
		[]fact.Subject,
		error,
	)
}
