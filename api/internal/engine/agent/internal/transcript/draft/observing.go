package draft

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type Observing interface {
	Observe(
		chatID string,
		runnerID string,
		deltaValue delta.RowDraftDelta,
	) *session.FeedDelta
	Snapshot(
		chatID string,
		st ledger.State,
	) (
		frames []session.FeedDelta,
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
