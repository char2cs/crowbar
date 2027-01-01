package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type Cancel interface {
	Cancel(
		ctx context.Context,
		threadID string,
		withdrawal runner.Withdrawal,
	) (
		withdrawn string,
		err error,
	)

	CancelPending(
		st ledger.State,
		reason string,
	) (
		[]ledger.Row,
		error,
	)
}
