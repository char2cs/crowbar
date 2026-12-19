package revive

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Reviver struct {
	deps Deps
}

func New(
	deps Deps,
) *Reviver {
	return &Reviver{deps: deps}
}

func (r *Reviver) Plan(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	delivery.Plan,
	error,
) {
	if err := r.deps.Providers.RequireEnabled(ctx, providerID); err != nil {
		return delivery.Plan{}, err
	}
	if err := r.deps.Guard.RequireNotBusy(ctx, threadID); err != nil {
		return delivery.Plan{}, err
	}
	target, err := r.deps.Agents.Resolve(ctx, threadID, providerID)
	if err != nil {
		return delivery.Plan{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	live, _ := r.deps.Runners.ByThread(threadID)
	return r.deps.Resolver.Resolve(ctx, threadID, providerID, live, target.Descriptor)
}

func (r *Reviver) Launch(
	ctx context.Context,
	held *hold.Hold,
	record threadrecord.Record,
	requestID string,
	text string,
	selection *modelselection.Chat,
	planned delivery.Plan,
) (
	submission.Submission,
	error,
) {
	planned.Selection = selection
	return r.deps.Carrier.Launch(ctx, held, request.Request{Record: record, ID: requestID, Text: text}, planned)
}
