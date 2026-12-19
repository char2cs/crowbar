package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type feedDrafts struct {
	root *stages
}

func (f feedDrafts) Snapshot(
	threadID string,
	st ledger.State,
) []ledger.FeedDelta {
	return f.root.ingest.watching.Snapshot(threadID, st)
}
