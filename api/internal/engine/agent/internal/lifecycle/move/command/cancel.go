package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Cancel interface {
	Cancel(
		ctx context.Context,
		threadID string,
		reason string,
	) error

	CancelPending(
		st ledger.State,
		reason string,
	) (
		[]ledger.Row,
		error,
	)
}
