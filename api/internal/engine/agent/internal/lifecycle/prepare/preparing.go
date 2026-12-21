package prepare

import (
	"context"
	"fmt"
	"slices"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type preparing struct {
	checks      SpawnChecks
	resolveSite func(record modelrecord.Record, runnerID, providerID string) (spawnsite.SpawnPaths, error)
	descriptors spawnport.SpawnDescriptors
	store       port.Ledger
	guard       func(chars []string, escape, threadID, text string) string
	materialize func(home, threadID, text string) string
	abandon     func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths)
}

func NewSpawnPrepare(
	checks SpawnChecks,
	resolveSite func(record modelrecord.Record, runnerID, providerID string) (spawnsite.SpawnPaths, error),
	descriptors spawnport.SpawnDescriptors,
	store port.Ledger,
	guard func(chars []string, escape, threadID, text string) string,
	materialize func(home, threadID, text string) string,
	abandon func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths),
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
	in spawnstep.SpawnInput,
) (
	prepared spawnflow.SpawnPrepared,
	err error,
) {
	pre, err := p.checks.Run(ctx, threadID, providerID, in.Selection)
	if err != nil {
		return spawnflow.SpawnPrepared{}, err
	}
	site, err := p.resolveSite(pre.Record, runnerID, providerID)
	if err != nil {
		return spawnflow.SpawnPrepared{}, err
	}
	prepared = spawnflow.SpawnPrepared{ThreadID: threadID, ProviderID: providerID, RunnerID: runnerID, Input: in, Pre: pre, Site: site}
	if err = p.resolve(ctx, &prepared); err != nil {
		p.abandon(ctx, runnerID, site)
		return spawnflow.SpawnPrepared{}, err
	}
	p.shapeMessages(&prepared)
	return prepared, nil
}

func (p *preparing) resolve(
	ctx context.Context,
	prepared *spawnflow.SpawnPrepared,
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
	prepared *spawnflow.SpawnPrepared,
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
