package access

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type Frames interface {
	FeedDelta(
		threadID string,
		delta session.FeedDelta,
	)
}
