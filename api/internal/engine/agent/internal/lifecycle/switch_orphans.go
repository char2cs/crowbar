package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchOrphans struct {
	store port.Ledger
	live  *RunnerLive
}

func NewSwitchOrphans(
	store port.Ledger,
	live *RunnerLive,
) *SwitchOrphans {
	return &SwitchOrphans{store: store, live: live}
}

func (o *SwitchOrphans) Settle(
	ctx context.Context,
	threadID string,
) (
	st transcript.AliasLedgerState,
	err error,
) {
	current, _ := o.live.ByThread(threadID)
	_, st, err = o.store.Do(ctx, threadID, o.settler(current.ID))
	if err != nil {
		return transcript.AliasLedgerState{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func (o *SwitchOrphans) settler(
	currentRunnerID string,
) func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error) {
	owned := func(runnerID string) bool {
		return runnerID == currentRunnerID || o.live.Launching(runnerID)
	}
	return func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		return transcript.LedgerSettleOrphaned(st, owned)
	}
}
