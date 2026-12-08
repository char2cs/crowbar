package transcript

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (r *Ingest) unrecorded(
	chatID string,
	runnerID string,
) RowUnrecorded {
	return RowUnrecorded{
		Answers:   r.drafts.Unrecorded(chatID, runnerID, "", KindAnswer),
		Reasoning: r.drafts.Unrecorded(chatID, runnerID, "", KindReasoning),
		Diff:      r.drafts.Unrecorded(chatID, runnerID, "", KindDiff),
	}
}

func (r *Ingest) publishLive(
	chatID string,
	runnerID string,
	delta RowDraftDelta,
) {
	if frame := r.drafts.Observe(chatID, runnerID, delta); frame != nil {
		r.deps.Frames.FeedDelta(chatID, *frame)
	}
}

func (r *Ingest) Snapshot(
	chatID string,
	st ledger.State,
) []ledger.FeedDelta {
	return r.drafts.Snapshot(chatID, st)
}

func (r *Ingest) ExitRows(
	st ledger.State,
	chatID string,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return Salvage(st, r.drafts.Unrecorded(chatID, runnerID, "", KindAnswer))
}

func (r *Ingest) LiveDiff(
	chatID string,
	runnerID string,
) string {
	return lastText(r.drafts.Unrecorded(chatID, runnerID, "", KindDiff), "")
}

func (r *Ingest) Retire(
	ctx context.Context,
	chatID string,
	runnerID string,
) {
	r.drafts.Forget(chatID, runnerID, "")
	r.settleUnclaimed(ctx, chatID, r.unbound.releaseRunner(chatID, runnerID))
}
