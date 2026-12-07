package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
		started ledger.RunnerStarted,
		ok bool,
		err error,
	)
}
