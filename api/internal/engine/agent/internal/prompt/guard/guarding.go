package guard

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type guarding struct {
	deps Deps
}

func (g *guarding) RequireIdle(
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

func (g *guarding) RequireAccepting(
	ctx context.Context,
	threadID string,
) error {
	st, err := g.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: thread work: %w", err)
	}
	if g.takes(ctx, threadID, st) {
		return nil
	}
	if err := g.RequireNotBusy(ctx, threadID); err != nil {
		return err
	}
	return g.RequireNoPending(ctx, threadID)
}

func (g *guarding) takes(
	ctx context.Context,
	threadID string,
	st ledger.State,
) bool {
	live, ok := g.deps.ByThread(threadID)
	if !ok {
		return false
	}
	target, err := g.deps.Target(ctx, threadID, live.ProviderID)
	return err == nil && g.TakesWhileWorking(st, live, target.Descriptor)
}

func (g *guarding) owed(
	ctx context.Context,
	threadID string,
	st ledger.State,
) bool {
	live, ok := g.deps.ByThread(threadID)
	if !ok || len(st.JoinedPrompts()) == 0 {
		return false
	}
	target, err := g.deps.Target(ctx, threadID, live.ProviderID)
	return err == nil && g.owes(st, live, target.Descriptor)
}

func (g *guarding) RequireNotBusy(
	ctx context.Context,
	threadID string,
) error {
	st, err := g.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: thread work: %w", err)
	}
	if st.Busy() || g.owed(ctx, threadID, st) {
		return submission.ErrBusy
	}
	g.deps.Commands(ctx, threadID)
	return nil
}

func (g *guarding) RequireNoPending(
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
