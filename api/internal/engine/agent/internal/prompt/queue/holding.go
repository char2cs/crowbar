package queue

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
)

func (q *queuing) Release(
	ctx context.Context,
	threadID string,
) error {
	_, _, err := q.deps.Ledger.Do(ctx, threadID, release)
	if err != nil {
		return fmt.Errorf("prompt: queue: release: %w", err)
	}
	return nil
}

func (q *queuing) OnBoot(
	ctx context.Context,
) error {
	threads, err := q.deps.Sweep.OpenChats(ctx)
	if err != nil {
		return fmt.Errorf("prompt: queue: boot: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		if _, _, err := q.deps.Ledger.Do(ctx, threadID, holdAfterRestart); err != nil {
			errs = append(errs, fmt.Errorf("prompt: queue: boot: %s: %w", threadID, err))
		}
	}
	return errors.Join(errs...)
}

func release(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	if _, held := st.Queue().Held(); !held {
		return nil, nil
	}
	return ledgerqueue.Release()
}

func holdAfterRestart(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	_, held := st.Queue().Held()
	if held || len(st.Queue().Waiting()) == 0 {
		return nil, nil
	}
	return ledgerqueue.Stop(ledgerqueue.Hold{Reason: prompt.ReasonDaemonRestart})
}
