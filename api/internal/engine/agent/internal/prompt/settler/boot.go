package settler

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func (s *settling) OnBoot(
	ctx context.Context,
) error {
	threads, err := s.deps.Sweep.OpenChats(ctx)
	if err != nil {
		return fmt.Errorf("prompt: boot settle: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		_, _, err := s.deps.Ledger.Do(ctx, threadID, settleAll)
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
	return prompt.Settle(st, anyPrompt, prompt.ReasonDaemonRestart)
}

func anyPrompt(
	prompt.Prompt,
) bool {
	return true
}
