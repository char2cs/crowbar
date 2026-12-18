package agent

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type noticeFailer struct {
	locks  *thread.LiveLocks
	ingest *transcript.Ingest
}

func (n noticeFailer) FailTurn(
	ctx context.Context,
	runner session.Runner,
	notice terminal.Notice,
) {
	unlock, err := n.locks.Lock(ctx, runner.CurrentChatID)
	if err != nil {
		slog.WarnContext(ctx, "agent: notice: hold the thread", "runner_id", runner.ID, "err", err)
		return
	}
	defer unlock()
	n.ingest.FailTurnOnNotice(ctx, runner, notice)
}
