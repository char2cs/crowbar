package frame

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type FeedLedger interface {
	State(
		ctx context.Context,
		threadID string,
	) (
		ledger.State,
		error,
	)
	Read(
		ctx context.Context,
		threadID string,
		afterSeq int64,
		limit int,
	) (
		[]ledger.Row,
		error,
	)
	Window(
		ctx context.Context,
		threadID string,
		spec WindowSpec,
	) (
		after int64,
		err error,
	)
	Earlier(
		ctx context.Context,
		threadID string,
		turnIDs []string,
		upto int64,
		limit int,
	) (
		[]ledger.Row,
		error,
	)
}
