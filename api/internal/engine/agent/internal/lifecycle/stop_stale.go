package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopStale struct {
	store port.Ledger
	live  *RunnerLive
}

func NewStopStale(
	store port.Ledger,
	live *RunnerLive,
) *StopStale {
	return &StopStale{store: store, live: live}
}

func (s *StopStale) Settle(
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
	return ledger.Stop(st, "", "")
}
