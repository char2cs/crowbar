package hub

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Pushing interface {
	Rows(
		threadID string,
		rows []ledger.Row,
	)
	Delta(
		threadID string,
		delta ledger.FeedDelta,
	)
	Live(
		threadID string,
		live state.Thread,
	)
}
