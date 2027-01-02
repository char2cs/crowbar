package run

import (
	"context"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
)

type Queue interface {
	ReleaseQueue(
		ctx context.Context,
		threadID string,
	) error
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
		takeBack string,
	) (
		retractor.Result,
		error,
	)
	Unqueue(
		ctx context.Context,
		threadID string,
		requestID string,
		takeBack string,
	) (
		retractor.Result,
		error,
	)
	Outcomes(
		ctx context.Context,
		threadID string,
		requestIDs []string,
	) (
		map[string]ledgerprompt.Outcome,
		error,
	)
}
