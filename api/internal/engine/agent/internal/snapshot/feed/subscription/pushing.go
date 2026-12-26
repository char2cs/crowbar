package subscription

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type Pushing interface {
	Rows(
		threadID string,
		rows []ledger.Row,
	)
	Delta(
		threadID string,
		delta session.FeedDelta,
	)
	Live(
		threadID string,
		live snapshot.Thread,
	)
}
