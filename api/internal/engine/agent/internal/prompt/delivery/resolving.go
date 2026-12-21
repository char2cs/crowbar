package delivery

import (
	"context"

	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const apiTransport = "api"

type resolving struct {
	deps Deps
}

func NewResolver(
	deps Deps,
) Resolver {
	return &resolving{deps: deps}
}

func (r *resolving) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
	live model.Runner,
	d *mapping.AliasDescriptor,
) (
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
	err error,
) {
	launch, err := r.deps.Plan(ctx, threadID, d)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	planned = modeldelivery.Plan[*mapping.AliasDescriptor]{
		Provider: providerID, Descriptor: d, Outgoing: live, Launch: launch, Resuming: launch.ResumeID != "",
	}
	if apiOnlyPrompts(d) {
		return r.deps.Handoff.Attach(ctx, threadID, planned)
	}
	return r.resolveTerminal(ctx, threadID, planned)
}

func (r *resolving) resolveTerminal(
	ctx context.Context,
	threadID string,
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	resolved modeldelivery.Plan[*mapping.AliasDescriptor],
	err error,
) {
	d := planned.Descriptor
	pick := r.deps.FreshSteps
	if planned.Resuming {
		pick = r.deps.ResumeSteps
	}
	steps, ok := pick(d)
	if !ok {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, submission.ErrUnsupported
	}
	planned.Steps = steps
	if err := r.deps.Require(ctx, threadID, planned.Outgoing, d); err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	resolved, err = r.deps.Handoff.Attach(ctx, threadID, planned)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	_, resumable := r.deps.ResumeArg(d)
	unsupported := planned.Resuming && !resumable
	if unsupported {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, submission.ErrUnsupported
	}
	return resolved, nil
}

func apiOnlyPrompts(
	d *mapping.AliasDescriptor,
) bool {
	return d.Runtime.Transport == apiTransport && d.Presentation.PromptSubmit == nil
}
