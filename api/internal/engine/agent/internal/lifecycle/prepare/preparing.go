package prepare

import (
	"context"
	"fmt"
	"slices"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type preparing struct {
	checks      SpawnChecks
	resolveSite func(record modelrecord.Record, runnerID, providerID string) (environment.Paths, error)
	descriptors supplier.Descriptors
	store       port.Ledger
	guard       func(chars []string, escape, threadID, text string) string
	materialize func(home, threadID, text string) string
	abandon     func(ctx context.Context, runnerID string, site environment.Paths)
}

func NewSpawnPrepare(
	checks SpawnChecks,
	resolveSite func(record modelrecord.Record, runnerID, providerID string) (environment.Paths, error),
	descriptors supplier.Descriptors,
	store port.Ledger,
	guard func(chars []string, escape, threadID, text string) string,
	materialize func(home, threadID, text string) string,
	abandon func(ctx context.Context, runnerID string, site environment.Paths),
) SpawnPrepare {
	return &preparing{
		checks: checks, resolveSite: resolveSite, descriptors: descriptors, store: store, guard: guard,
		materialize: materialize, abandon: abandon,
	}
}

func (p *preparing) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in step.Input,
) (
	prepared flow.Prepared,
	err error,
) {
	pre, err := p.checks.Run(ctx, threadID, providerID, in.Selection)
	if err != nil {
		return flow.Prepared{}, err
	}
	site, err := p.resolveSite(pre.Record, runnerID, providerID)
	if err != nil {
		return flow.Prepared{}, err
	}
	prepared = flow.Prepared{ThreadID: threadID, ProviderID: providerID, RunnerID: runnerID, Input: in, Pre: pre, Site: site}
	if err = p.resolve(ctx, &prepared); err != nil {
		p.abandon(ctx, runnerID, site)
		return flow.Prepared{}, err
	}
	p.shapeMessages(&prepared)
	return prepared, nil
}

func (p *preparing) resolve(
	ctx context.Context,
	prepared *flow.Prepared,
) error {
	d, err := p.descriptors.Get(ctx, prepared.ProviderID)
	if err != nil {
		return fmt.Errorf("lifecycle: spawn runner: resolve descriptor: %w", err)
	}
	launch, err := p.launch(ctx, prepared.ThreadID, d, prepared.Input.Launch)
	if err != nil {
		return err
	}
	steps, err := LaunchSteps(launch, d)
	if err != nil {
		return err
	}
	if !prepared.Pre.MCPOn {
		d = withoutTools(d)
	}
	prepared.Descriptor, prepared.Launch, prepared.SessionSteps = d, launch, steps
	return nil
}

func (p *preparing) launch(
	ctx context.Context,
	threadID string,
	d *spawn.AliasDescriptor,
	planned *delivery.SessionLaunch,
) (
	launchValue delivery.SessionLaunch,
	err error,
) {
	if planned != nil {
		return *planned, nil
	}
	st, err := p.store.State(ctx, threadID)
	if err != nil {
		return delivery.SessionLaunch{}, fmt.Errorf("lifecycle: plan launch: %w", err)
	}
	return PlanLaunch(st, d)
}

func (p *preparing) shapeMessages(
	prepared *flow.Prepared,
) {
	chars, escape := leadingSigils(prepared.Descriptor)
	in := prepared.Input
	guarded := p.guard(chars, escape, prepared.ThreadID, in.PromptMessage)
	prepared.PromptMessage = in.MoveNote + p.materialize(prepared.Site.Home, prepared.ThreadID, guarded)
	prepared.Conversation = p.materialize(prepared.Site.Home, prepared.ThreadID, in.Conversation)
}

func leadingSigils(
	d *spawn.AliasDescriptor,
) (
	chars []string,
	escape string,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.LeadingSigils == nil {
		return nil, ""
	}
	return slices.Clone(submit.LeadingSigils.Chars), submit.LeadingSigils.Escape
}

func withoutTools(
	d *spawn.AliasDescriptor,
) *spawn.AliasDescriptor {
	stripped := *d
	stripped.MCPInject = nil
	return &stripped
}
