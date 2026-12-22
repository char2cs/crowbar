package event

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type FrameSink interface {
	FeedDelta(
		chatID string,
		delta session.FeedDelta,
	)
}
