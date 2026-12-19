package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
)

const apiTransport = "api"

type Resolver struct {
	deps Deps
}

func NewResolver(
	deps Deps,
) *Resolver {
	return &Resolver{deps: deps}
}

func (r *Resolver) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
	live session.Runner,
	d *mapping.AliasDescriptor,
) (
	planned Plan,
	err error,
) {
	launch, err := r.deps.Launches.Plan(ctx, threadID, d)
	if err != nil {
		return Plan{}, err
	}
	planned = Plan{
		Provider: providerID, Descriptor: d, Outgoing: live, Launch: launch, Resuming: launch.ResumeID != "",
	}
	if apiOnlyPrompts(d) {
		return r.deps.Handoff.Attach(ctx, threadID, planned)
	}
	return r.resolveTerminal(ctx, threadID, planned)
}

func (r *Resolver) resolveTerminal(
	ctx context.Context,
	threadID string,
	planned Plan,
) (
	resolved Plan,
	err error,
) {
	d := planned.Descriptor
	pick := r.deps.Plans.FreshPromptSteps
	if planned.Resuming {
		pick = r.deps.Plans.ResumePromptSteps
	}
	steps, ok := pick(d)
	if !ok {
		return Plan{}, refusal.ErrUnsupported
	}
	planned.Steps = steps
	if err := r.deps.Restarter.Require(ctx, threadID, planned.Outgoing, d); err != nil {
		return Plan{}, err
	}
	resolved, err = r.deps.Handoff.Attach(ctx, threadID, planned)
	if err != nil {
		return Plan{}, err
	}
	_, resumable := r.deps.Args.ResumeArg(d)
	unsupported := planned.Resuming && !resumable
	if unsupported {
		return Plan{}, refusal.ErrUnsupported
	}
	return resolved, nil
}

func apiOnlyPrompts(
	d *mapping.AliasDescriptor,
) bool {
	return d.Runtime.Transport == apiTransport && d.Presentation.PromptSubmit == nil
}
