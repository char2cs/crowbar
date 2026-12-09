package prompt

import (
	"context"
	"fmt"
)

func (p *Prompt) requireIdle(
	ctx context.Context,
	threadID string,
	runnerID string,
) error {
	current, ok := p.deps.Runners.ByThread(threadID)
	if !ok {
		return ErrSessionUnavailable
	}
	if current.ID != runnerID {
		return ErrBusy
	}
	return p.requireNotBusy(ctx, threadID)
}

func (p *Prompt) requireAccepting(
	ctx context.Context,
	threadID string,
) error {
	if err := p.requireNotBusy(ctx, threadID); err != nil {
		return err
	}
	return p.requireNoPending(ctx, threadID)
}

func (p *Prompt) requireNotBusy(
	ctx context.Context,
	threadID string,
) error {
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: thread work: %w", err)
	}
	if st.Busy() {
		return ErrBusy
	}
	return nil
}

func (p *Prompt) requireNoPending(
	ctx context.Context,
	threadID string,
) error {
	st, err := p.settleOrphaned(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: guard: %w", err)
	}
	if len(st.PendingPrompts()) > 0 {
		return ErrBusy
	}
	return nil
}
