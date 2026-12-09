package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type FeedLedger interface {
	State(
		ctx context.Context,
		threadID string,
	) (
		transcript.AliasLedgerState,
		error,
	)
	Read(
		ctx context.Context,
		threadID string,
		afterSeq int64,
		limit int,
	) (
		[]transcript.AliasLedgerRow,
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
