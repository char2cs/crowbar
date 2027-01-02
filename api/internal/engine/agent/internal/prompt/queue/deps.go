package queue

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Ledger           ledger.Ledger
	Sweep            ledger.Sweep
	Record           func(ctx context.Context, threadID string) (record.Record, error)
	AtTerminal       func(threadID string) bool
	RequireAccepting func(ctx context.Context, threadID string) error
	Normalise        func(text, clientRequestID string) (requestID string, err error)
	Deliver          func(
		ctx context.Context,
		threadID string,
		text string,
		clientRequestID string,
		providerID string,
		chosen *selection.Chat,
	) (submission.Submission, error)
}
