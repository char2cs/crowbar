package feed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Drafts interface {
	Snapshot(
		threadID string,
		st transcript.AliasLedgerState,
	) []transcript.AliasLedgerFeedDelta
}
