package switcher

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Deps struct {
	Holds            *lease.Holds
	ByThread         func(threadID string) (runner model.Runner, ok bool)
	Enter            func(ctx context.Context, threadID string, current model.Phase) (leave func())
	ReplacementPhase func(threadID string) model.Phase
	Validate         func(ctx context.Context, threadID, providerID string, selection *modelselection.Chat) error
	Commit           func(ctx context.Context, threadID string, selection *modelselection.Chat) error
	Held             func(
		ctx context.Context,
		held *lease.Hold,
		threadID string,
		text string,
		clientRequestID string,
		admit submission.Admit,
	) (submission.Submission, error)
	Plan   func(ctx context.Context, threadID, providerID string) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
	Launch func(
		ctx context.Context,
		held *lease.Hold,
		record record.Record,
		requestID string,
		text string,
		selection *modelselection.Chat,
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (submission.Submission, error)
}
