package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type feedDrafts struct {
	root *stages
}

func (f feedDrafts) Snapshot(
	threadID string,
	st ledger.State,
) []session.FeedDelta {
	return f.root.ingest.watching.Snapshot(threadID, st)
}
