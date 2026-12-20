package halt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopStale interface {
	Settle(
		ctx context.Context,
		threadID string,
	) error
}

type stopStale struct {
	store port.Ledger
	live  *live.RunnerLive
}

func NewStopStale(
	store port.Ledger,
	live *live.RunnerLive,
) StopStale {
	return &stopStale{store: store, live: live}
}

func (s *stopStale) Settle(
	ctx context.Context,
	threadID string,
) error {
	if _, live := s.live.ByThread(threadID); live {
		return nil
	}
	_, _, err := s.store.Do(ctx, threadID, endBusyWork)
	if err != nil {
		return fmt.Errorf("lifecycle: settle stale work: %w", err)
	}
	return nil
}

func endBusyWork(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	if !st.Busy() {
		return nil, nil
	}
	return runner.Stop(st, "", "")
}
