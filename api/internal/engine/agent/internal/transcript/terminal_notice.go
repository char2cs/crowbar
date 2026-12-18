package transcript

import (
	"context"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func (r *Ingest) FailTurnOnNotice(
	ctx context.Context,
	runner session.Runner,
	notice terminal.Notice,
) {
	chatID, err := r.chatForRunner(ctx, runner)
	if err != nil {
		return
	}
	live := r.unrecorded(chatID, runner.ID)
	rows, _, err := r.deps.Ledger.Do(ctx, chatID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if !noticeEnds(st, runner.ID) {
			return nil, nil
		}
		return noticeRows(st, runner.ID, notice, live)
	})
	if err != nil {
		slog.WarnContext(ctx, "transcript: fail turn on terminal notice", "chat_id", chatID, "err", err)
		return
	}
	if len(rows) == 0 {
		return
	}
	r.drafts.Forget(chatID, runner.ID, "")
	slog.InfoContext(ctx, "transcript: a terminal notice ended the turn",
		"chat_id", chatID, "runner_id", runner.ID, "notice", notice.Kind)
}

func noticeEnds(
	st ledger.State,
	runnerID string,
) bool {
	if turn, running := st.RunningTurn(); running {
		return turn.RunnerID == runnerID
	}
	return slices.ContainsFunc(st.PendingPrompts(), func(prompt ledger.Prompt) bool {
		return prompt.RunnerID == runnerID
	})
}
