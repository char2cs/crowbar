package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type FrameSink interface {
	FeedDelta(
		chatID string,
		delta ledger.FeedDelta,
	)
}
