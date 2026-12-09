package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) replayPrior(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) (
	submission domain.AgentPromptSubmission,
	done bool,
	err error,
) {
	st, err := p.settleOrphaned(ctx, threadID)
	if err != nil {
		return domain.AgentPromptSubmission{}, true, fmt.Errorf("prompt: send: %w", err)
	}
	prior, replay, err := priorPrompt(st, requestID, text)
	if err != nil {
		return domain.AgentPromptSubmission{}, true, err
	}
	if !replay {
		return domain.AgentPromptSubmission{}, false, nil
	}
	carrier, ok := p.deps.Runners.ByRunner(prior.RunnerID)
	if !ok {
		return domain.AgentPromptSubmission{}, true, fmt.Errorf("prompt: send: resend: carrier: %w", thread.ErrNoLiveRunner)
	}
	return domain.AgentPromptSubmission{RunnerID: prior.RunnerID, TerminalSessionID: carrier.TerminalSession}, true, nil
}

func (p *Prompt) settleOrphaned(
	ctx context.Context,
	threadID string,
) (
	ledger.State,
	error,
) {
	live, _ := p.deps.Runners.ByThread(threadID)
	_, st, err := p.deps.Ledger.Do(
		ctx,
		threadID,
		func(
			st ledger.State,
		) (
			[]ledger.Row,
			error,
		) {
			return ledger.SettleOrphaned(
				st,
				func(
					runnerID string,
				) bool {
					return runnerID == live.ID || p.deps.Launches.Launching(runnerID)
				},
			)
		},
	)
	if err != nil {
		return ledger.State{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func priorPrompt(
	st ledger.State,
	requestID string,
	text string,
) (
	prior ledger.Prompt,
	replay bool,
	err error,
) {
	prior, ok := st.Receipt(requestID)
	if !ok {
		return prior, false, nil
	}
	if prior.Text != text || prior.Status == ledger.PromptStatusSettled {
		return prior, false, ErrRequestIDConflict
	}
	return prior, true, nil
}
