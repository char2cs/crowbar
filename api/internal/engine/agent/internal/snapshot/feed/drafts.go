package feed

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Drafts interface {
	Snapshot(
		threadID string,
		st ledger.State,
	) []ledger.FeedDelta
}
