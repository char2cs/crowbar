package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchOrphans struct {
	Store port.Ledger
	Live  *live.RunnerLive
}

func NewSwitchOrphans(
	store port.Ledger,
	live *live.RunnerLive,
) *SwitchOrphans {
	return &SwitchOrphans{Store: store, Live: live}
}

func (o *SwitchOrphans) Settle(
	ctx context.Context,
	threadID string,
) (
	st ledger.State,
	err error,
) {
	current, _ := o.Live.ByThread(threadID)
	_, st, err = o.Store.Do(ctx, threadID, o.settler(current.ID))
	if err != nil {
		return ledger.State{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func (o *SwitchOrphans) settler(
	currentRunnerID string,
) func(ledger.State) ([]ledger.Row, error) {
	owned := func(runnerID string) bool {
		return runnerID == currentRunnerID || o.Live.Launching(runnerID)
	}
	return func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.SettleOrphaned(st, owned)
	}
}
