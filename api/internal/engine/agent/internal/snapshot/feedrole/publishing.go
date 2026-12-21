package feedrole

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Publishing interface {
	Appended(
		threadID string,
		rows []ledger.Row,
	)
	Delta(
		threadID string,
		delta session.FeedDelta,
	)
	Announce(
		announcement state.Announcement,
	)
}
