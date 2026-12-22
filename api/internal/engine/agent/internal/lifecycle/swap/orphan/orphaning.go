package orphan

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type orphaning struct {
	store ledgerport.Ledger
	live  table.Table[runnerexit.Exit]
}

func NewOrphan(
	store ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
) Orphan {
	return &orphaning{store: store, live: live}
}

func (o *orphaning) Settle(
	ctx context.Context,
	threadID string,
) (
	st ledger.State,
	err error,
) {
	current, _ := o.live.ByThread(threadID)
	_, st, err = o.store.Do(ctx, threadID, o.settler(current.ID))
	if err != nil {
		return ledger.State{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func (o *orphaning) settler(
	currentRunnerID string,
) func(ledger.State) ([]ledger.Row, error) {
	owned := func(runnerID string) bool {
		return runnerID == currentRunnerID || o.live.Launching(runnerID)
	}
	return func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return prompt.SettleOrphaned(st, owned)
	}
}
