package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type feedDrafts struct {
	root *stages
}

func (f feedDrafts) Snapshot(
	threadID string,
	st transcript.AliasLedgerState,
) []transcript.AliasLedgerFeedDelta {
	return f.root.ingest.ingest.Snapshot(threadID, st)
}
