package prompt

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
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
			st ledger.State,
		) (
			[]ledger.Row,
			error,
		) {
			return ledger.Settle(
				st,
				func(
					prompt ledger.Prompt,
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
		return ledger.ReasonSessionLost
	case errors.Is(cause, thread.ErrStopped):
		return ledger.ReasonStopped
	}
	return ledger.ReasonDeliveryFailed
}

func (p *Prompt) settle(
	ctx context.Context,
	threadID string,
	decide func(
		ledger.State,
	) (
		[]ledger.Row,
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
