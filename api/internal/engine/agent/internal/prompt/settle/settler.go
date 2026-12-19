package settle

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Settler struct {
	deps Deps
}

func New(
	deps Deps,
) *Settler {
	return &Settler{deps: deps}
}

func (s *Settler) Fail(
	ctx context.Context,
	threadID string,
	requestID string,
	cause error,
) error {
	reason := failureReason(cause)
	s.settle(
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

func (s *Settler) Orphaned(
	ctx context.Context,
	threadID string,
) (
	transcript.AliasLedgerState,
	error,
) {
	live, _ := s.deps.Runners.ByThread(threadID)
	_, st, err := s.deps.Ledger.Do(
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
					return runnerID == live.ID || s.deps.Launches.Launching(runnerID)
				},
			)
		},
	)
	if err != nil {
		return transcript.AliasLedgerState{}, fmt.Errorf("pending prompts: ledger: %w", err)
	}
	return st, nil
}

func (s *Settler) settle(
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
	if _, _, err := s.deps.Ledger.Do(ctx, threadID, decide); err != nil {
		slog.ErrorContext(ctx, "prompt: settle pending prompt", "thread_id", threadID, "err", err)
	}
}
