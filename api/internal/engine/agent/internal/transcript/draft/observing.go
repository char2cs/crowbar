package draft

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
)

type Observing interface {
	Observe(
		chatID string,
		runnerID string,
		deltaValue delta.RowDraftDelta,
	) *ledger.FeedDelta
	Snapshot(
		chatID string,
		st ledger.State,
	) (
		frames []ledger.FeedDelta,
	)
	Unrecorded(
		chatID string,
		runnerID string,
		turnID string,
		kind string,
	) (
		texts []delta.RowDraftText,
	)
}
