package ingest

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	resumesession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

type runnerTurns struct {
	live     table.Table[runnerexit.Exit]
	sessions *late.Late[resumesession.ResumeSessions]
}

func NewRunnerTurns(
	live table.Table[runnerexit.Exit],
	sessions *late.Late[resumesession.ResumeSessions],
) runnerport.Turns {
	return runnerTurns{live: live, sessions: sessions}
}

func (r runnerTurns) TurnRunner(
	runnerID string,
	open func(model.Runner) error,
) (
	opened bool,
	err error,
) {
	runner, opened := r.live.ByRunner(runnerID)
	if !opened {
		return false, nil
	}
	r.live.InTurnOrder(runner.CurrentChatID, func() {
		if runner, opened = r.live.Unending(runnerID); opened {
			err = open(runner)
		}
	})
	return opened, err
}

func (r runnerTurns) HandleSessionStart(
	ctx context.Context,
	runner model.Runner,
	event canonical.Event,
) error {
	sessions, err := r.sessions.Get()
	if err != nil {
		return fmt.Errorf("agent: handle session start of runner %s: %w", runner.ID, err)
	}
	return sessions.HandleSessionStart(ctx, runner, event)
}
