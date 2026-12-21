package settle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type stopStaleStopping struct {
	store port.Ledger
	live  table.Table[runnerexit.Exit]
}

func NewStopStale(
	store port.Ledger,
	live table.Table[runnerexit.Exit],
) StopStale {
	return &stopStaleStopping{store: store, live: live}
}

func (s *stopStaleStopping) Settle(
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
