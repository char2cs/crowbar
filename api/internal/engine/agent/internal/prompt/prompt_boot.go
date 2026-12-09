package prompt

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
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
	st transcript.AliasLedgerState,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	return transcript.LedgerSettle(st, anyPrompt, transcript.LedgerReasonDaemonRestart)
}

func anyPrompt(
	transcript.AliasLedgerPrompt,
) bool {
	return true
}
