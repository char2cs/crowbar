package stream

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type feedDrafts struct {
	watching *late.Late[intake.Watching]
}

func (f feedDrafts) Snapshot(
	threadID string,
	st ledger.State,
) []session.FeedDelta {
	watching, err := f.watching.Get()
	if err != nil {
		slog.Error("agent: snapshot drafts", "thread", threadID, "err", err)
		return nil
	}
	return watching.Snapshot(threadID, st)
}
