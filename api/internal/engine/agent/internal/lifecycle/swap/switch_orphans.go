package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchOrphans interface {
	Settle(
		ctx context.Context,
		threadID string,
	) (
		st ledger.State,
		err error,
	)
}

type switchOrphans struct {
	store port.Ledger
	live  *live.RunnerLive
}

func NewSwitchOrphans(
	store port.Ledger,
	live *live.RunnerLive,
) SwitchOrphans {
	return &switchOrphans{store: store, live: live}
}

func (o *switchOrphans) Settle(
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

func (o *switchOrphans) settler(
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
