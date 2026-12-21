package feed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type Drafts interface {
	Snapshot(
		threadID string,
		st ledger.State,
	) []session.FeedDelta
}
