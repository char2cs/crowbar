package prompt

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (p *Prompt) fail(
	ctx context.Context,
	threadID string,
	requestID string,
	cause error,
) error {
	reason := failureReason(cause)
	p.settle(
		ctx,
		threadID,
		func(
			st transcript.AliasLedgerState,
		) (
			[]transcript.AliasLedgerRow,
			error,
		) {
			return transcript.LedgerSettle(
				st,
				func(
					prompt transcript.AliasLedgerPrompt,
				) bool {
					return prompt.RequestID == requestID
				},
				reason,
			)
		},
	)
	return cause
}

func failureReason(
	cause error,
) string {
	switch {
	case errors.Is(cause, ErrSessionLost):
		return transcript.LedgerReasonSessionLost
	case errors.Is(cause, fault.ErrStopped):
		return transcript.LedgerReasonStopped
	}
	return transcript.LedgerReasonDeliveryFailed
}

func (p *Prompt) settle(
	ctx context.Context,
	threadID string,
	decide func(
		transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	),
) {
	ctx = context.WithoutCancel(ctx)
	if _, _, err := p.deps.Ledger.Do(ctx, threadID, decide); err != nil {
		slog.ErrorContext(ctx, "prompt: settle pending prompt", "thread_id", threadID, "err", err)
	}
}

func uncertainOutcome(
	ctx context.Context,
	stage string,
	cause error,
) error {
	attrs := []any{"stage", stage}
	if cause != nil {
		attrs = append(attrs, "err", cause)
	}
	slog.ErrorContext(ctx, "prompt: delivery outcome is uncertain", attrs...)
	return ErrOutcomeUnknown
}
