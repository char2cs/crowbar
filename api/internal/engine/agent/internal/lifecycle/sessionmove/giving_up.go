package sessionmove

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type givingUp struct {
	store      ledgerport.Ledger
	live       table.Table[runnerexit.Exit]
	endOffLock func(ctx context.Context, runner model.Runner, cause string)
	touch      progress.Snapshots
}

func NewGiveUp(
	store ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
	endOffLock func(ctx context.Context, runner model.Runner, cause string),
	touch progress.Snapshots,
) GiveUp {
	return &givingUp{store: store, live: live, endOffLock: endOffLock, touch: touch}
}

func (g *givingUp) GiveUp(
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
		g.endOffLock(ctx, runner, model.AgentExitMoved)
	}
	g.touch.Touch(ctx, owner)
	return nil
}
