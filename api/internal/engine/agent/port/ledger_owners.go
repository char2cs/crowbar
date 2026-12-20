package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type LedgerOwners interface {
	SessionOwner(
		ctx context.Context,
		provider string,
		sessionID string,
	) (
		chatID string,
		ok bool,
		err error,
	)
	RelayOwner(
		ctx context.Context,
		relayID string,
	) (
		chatID string,
		ok bool,
		err error,
	)
	RunnerStart(
		ctx context.Context,
		runnerID string,
	) (
		chatID string,
		started runner.RunnerStarted,
		ok bool,
		err error,
	)
}
