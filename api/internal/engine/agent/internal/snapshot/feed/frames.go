package feed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feedrole"
)

type Frames interface {
	FeedDelta(
		threadID string,
		delta session.FeedDelta,
	)
}

type frames struct {
	feed feedrole.Publishing
}

func NewFrames(
	feed feedrole.Publishing,
) Frames {
	return &frames{feed: feed}
}

func (f *frames) FeedDelta(
	threadID string,
	delta session.FeedDelta,
) {
	f.feed.Delta(threadID, delta)
}
