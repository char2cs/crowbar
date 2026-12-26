package access

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type deltaRelay struct {
	feed Publishing
}

func NewFrames(
	feed Publishing,
) Frames {
	return &deltaRelay{feed: feed}
}

func (f *deltaRelay) FeedDelta(
	threadID string,
	delta session.FeedDelta,
) {
	f.feed.Delta(threadID, delta)
}
