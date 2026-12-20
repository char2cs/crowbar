package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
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
	live model.Runner,
	d *mapping.AliasDescriptor,
) (
	planned Plan,
	err error,
) {
	launch, err := r.deps.Plan(ctx, threadID, d)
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
	pick := r.deps.FreshSteps
	if planned.Resuming {
		pick = r.deps.ResumeSteps
	}
	steps, ok := pick(d)
	if !ok {
		return Plan{}, submission.ErrUnsupported
	}
	planned.Steps = steps
	if err := r.deps.Require(ctx, threadID, planned.Outgoing, d); err != nil {
		return Plan{}, err
	}
	resolved, err = r.deps.Handoff.Attach(ctx, threadID, planned)
	if err != nil {
		return Plan{}, err
	}
	_, resumable := r.deps.ResumeArg(d)
	unsupported := planned.Resuming && !resumable
	if unsupported {
		return Plan{}, submission.ErrUnsupported
	}
	return resolved, nil
}

func apiOnlyPrompts(
	d *mapping.AliasDescriptor,
) bool {
	return d.Runtime.Transport == apiTransport && d.Presentation.PromptSubmit == nil
}
