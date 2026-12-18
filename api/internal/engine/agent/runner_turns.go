package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type runnerTurns struct {
	root *stages
}

func (r runnerTurns) TurnRunner(
	runnerID string,
	open func(session.Runner) error,
) (
	opened bool,
	err error,
) {
	live := r.root.live.table
	runner, opened := live.ByRunner(runnerID)
	if !opened {
		return false, nil
	}
	live.InTurnOrder(runner.CurrentChatID, func() {
		if runner, opened = live.Unending(runnerID); opened {
			err = open(runner)
		}
	})
	return opened, err
}

func (r runnerTurns) HandleSessionStart(
	ctx context.Context,
	runner session.Runner,
	event canonical.Event,
) error {
	return r.root.sessions.sessions.HandleSessionStart(ctx, runner, event)
}
