package prompt

import (
	"context"
	"fmt"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (p *Prompt) replayPrior(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) (
	submission modelsubmission.Submission,
	done bool,
	err error,
) {
	st, err := p.settleOrphaned(ctx, threadID)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: %w", err)
	}
	prior, replay, err := priorPrompt(st, requestID, text)
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	if !replay {
		return modelsubmission.Submission{}, false, nil
	}
	carrier, ok := p.deps.Runners.ByRunner(prior.RunnerID)
	if !ok {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: resend: carrier: %w", fault.ErrNoLiveRunner)
	}
	return modelsubmission.Submission{RunnerID: prior.RunnerID, TerminalSessionID: carrier.TerminalSession}, true, nil
}

func (p *Prompt) settleOrphaned(
	ctx context.Context,
	threadID string,
) (
	transcript.AliasLedgerState,
	error,
) {
	live, _ := p.deps.Runners.ByThread(threadID)
	_, st, err := p.deps.Ledger.Do(
		ctx,
		threadID,
		func(
			st transcript.AliasLedgerState,
		) (
			[]transcript.AliasLedgerRow,
			error,
		) {
			return transcript.LedgerSettleOrphaned(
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
		return transcript.AliasLedgerState{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func priorPrompt(
	st transcript.AliasLedgerState,
	requestID string,
	text string,
) (
	prior transcript.AliasLedgerPrompt,
	replay bool,
	err error,
) {
	prior, ok := st.Receipt(requestID)
	if !ok {
		return prior, false, nil
	}
	if prior.Text != text || prior.Status == transcript.LedgerPromptStatusSettled {
		return prior, false, ErrRequestIDConflict
	}
	return prior, true, nil
}
