package settle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type staleStopping struct {
	store ledgerport.Ledger
	live  table.Table[runnerexit.Exit]
}

func NewStale(
	store ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
) Stale {
	return &staleStopping{store: store, live: live}
}

func (s *staleStopping) Settle(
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
	return runner.Stop(st, "", "", prompt.ReasonStopped)
}
