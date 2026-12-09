package prompt

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (p *Prompt) SettleOnBoot(
	ctx context.Context,
) error {
	threads, err := p.deps.Sweep.OpenChats(ctx)
	if err != nil {
		return fmt.Errorf("prompt: boot settle: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		_, _, err := p.deps.Ledger.Do(ctx, threadID, settleAll)
		if err != nil {
			errs = append(errs, fmt.Errorf("prompt: boot settle: %s: %w", threadID, err))
		}
	}
	return errors.Join(errs...)
}

func settleAll(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Settle(st, anyPrompt, ledger.ReasonDaemonRestart)
}

func anyPrompt(
	ledger.Prompt,
) bool {
	return true
}
