package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
		keep []string,
	) (
		after int64,
		err error,
	)
}
