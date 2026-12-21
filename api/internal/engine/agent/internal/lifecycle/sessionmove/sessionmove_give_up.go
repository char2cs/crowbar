package sessionmove

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type GiveUp interface {
	GiveUp(
		ctx context.Context,
		owner string,
		toThread string,
		providerID string,
		sessionID string,
	) error
}

type giveUp struct {
	store port.Ledger
	live  table.Table[runlive.RunnerExit]
	ender runner.Ender
	touch progress.Snapshots
}

func NewGiveUp(
	store port.Ledger,
	live table.Table[runlive.RunnerExit],
	ender runner.Ender,
	touch progress.Snapshots,
) GiveUp {
	return &giveUp{store: store, live: live, ender: ender, touch: touch}
}

func (g *giveUp) GiveUp(
	ctx context.Context,
	owner string,
	toThread string,
	providerID string,
	sessionID string,
) error {
	runner, live := g.live.ByThread(owner)
	carrier := ""
	if live && runner.ProviderID == providerID {
		carrier = runner.ID
	}
	rows, _, err := g.store.Do(ctx, owner, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return modelrunner.MoveAway(st, providerID, sessionID, toThread, carrier)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: give up the session: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	if carrier != "" {
		g.ender.EndOffLock(ctx, runner, model.AgentExitMoved)
	}
	g.touch.Touch(ctx, owner)
	return nil
}
