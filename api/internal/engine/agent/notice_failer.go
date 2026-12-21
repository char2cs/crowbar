package agent

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingestrole"
)

type noticeFailer struct {
	locks  exclusion.Locks
	ingest ingestrole.Watching
}

func (n noticeFailer) FailTurn(
	ctx context.Context,
	runner model.Runner,
	notice provider.TerminalNotice,
) {
	unlock, err := n.locks.Lock(ctx, runner.CurrentChatID)
	if err != nil {
		slog.WarnContext(ctx, "agent: notice: hold the thread", "runner_id", runner.ID, "err", err)
		return
	}
	defer unlock()
	n.ingest.FailTurnOnNotice(ctx, runner, notice)
}
