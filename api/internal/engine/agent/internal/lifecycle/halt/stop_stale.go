package halt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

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
	live  table.Table[runlive.RunnerExit]
}

func NewStopStale(
	store port.Ledger,
	live table.Table[runlive.RunnerExit],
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
