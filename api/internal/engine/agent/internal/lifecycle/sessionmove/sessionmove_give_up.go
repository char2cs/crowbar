package sessionmove

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type GiveUp struct {
	Store port.Ledger
	Live  *live.RunnerLive
	ender runner.Ender
	touch thread.LiveSnapshots
}

func NewGiveUp(
	store port.Ledger,
	live *live.RunnerLive,
	ender runner.Ender,
	touch thread.LiveSnapshots,
) *GiveUp {
	return &GiveUp{Store: store, Live: live, ender: ender, touch: touch}
}

func (g *GiveUp) GiveUp(
	ctx context.Context,
	owner string,
	toThread string,
	providerID string,
	sessionID string,
) error {
	runner, live := g.Live.ByThread(owner)
	carrier := ""
	if live && runner.ProviderID == providerID {
		carrier = runner.ID
	}
	rows, _, err := g.Store.Do(ctx, owner, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.MoveAway(st, providerID, sessionID, toThread, carrier)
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
