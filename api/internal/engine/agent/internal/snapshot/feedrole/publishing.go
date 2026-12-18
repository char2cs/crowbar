package feedrole

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Publishing interface {
	Appended(
		threadID string,
		rows []ledger.Row,
	)
	Delta(
		threadID string,
		delta ledger.FeedDelta,
	)
	Announce(
		announcement state.Announcement,
	)
}
