package guard

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Guard struct {
	deps Deps
}

func New(
	deps Deps,
) *Guard {
	return &Guard{deps: deps}
}

func (g *Guard) RequireIdle(
	ctx context.Context,
	threadID string,
	runnerID string,
) error {
	current, ok := g.deps.ByThread(threadID)
	if !ok {
		return submission.ErrSessionUnavailable
	}
	if current.ID != runnerID {
		return submission.ErrBusy
	}
	return g.RequireNotBusy(ctx, threadID)
}

func (g *Guard) RequireAccepting(
	ctx context.Context,
	threadID string,
) error {
	if err := g.RequireNotBusy(ctx, threadID); err != nil {
		return err
	}
	return g.RequireNoPending(ctx, threadID)
}

func (g *Guard) RequireNotBusy(
	ctx context.Context,
	threadID string,
) error {
	st, err := g.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: thread work: %w", err)
	}
	if st.Busy() {
		return submission.ErrBusy
	}
	return nil
}

func (g *Guard) RequireNoPending(
	ctx context.Context,
	threadID string,
) error {
	st, err := g.deps.Orphaned(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: guard: %w", err)
	}
	if len(st.PendingPrompts()) > 0 {
		return submission.ErrBusy
	}
	return nil
}
