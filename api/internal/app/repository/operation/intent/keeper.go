package intent

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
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
		domain.IdempotencyKey,
		error,
	)
	OpenByThread(
		ctx context.Context,
		thread domain.ThreadID,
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
