package prepare

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnPrepare interface {
	Run(
		ctx context.Context,
		threadID string,
		providerID string,
		runnerID string,
		in launch.SpawnInput,
	) (
		prepared SpawnPrepared,
		err error,
	)
}

type spawnPrepare struct {
	checks      SpawnChecks
	site        render.SpawnSite
	descriptors spawnport.SpawnDescriptors
	store       port.Ledger
	sigils      SpawnSigilGuard
	attachments SpawnAttachmentText
	abandon     abandon.SpawnAbandon
}

func NewSpawnPrepare(
	checks SpawnChecks,
	site render.SpawnSite,
	descriptors spawnport.SpawnDescriptors,
	store port.Ledger,
	sigils SpawnSigilGuard,
	attachments SpawnAttachmentText,
	abandon abandon.SpawnAbandon,
) SpawnPrepare {
	return &spawnPrepare{
		checks: checks, site: site, descriptors: descriptors, store: store, sigils: sigils,
		attachments: attachments, abandon: abandon,
	}
}

func (p *spawnPrepare) Run(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in launch.SpawnInput,
) (
	prepared SpawnPrepared,
	err error,
) {
	pre, err := p.checks.Run(ctx, threadID, providerID, in.Selection)
	if err != nil {
		return SpawnPrepared{}, err
	}
	site, err := p.site.Resolve(pre.Record, runnerID, providerID)
	if err != nil {
		return SpawnPrepared{}, err
	}
	prepared = SpawnPrepared{ThreadID: threadID, ProviderID: providerID, RunnerID: runnerID, Input: in, Pre: pre, Site: site}
	if err = p.resolve(ctx, &prepared); err != nil {
		p.abandon.Abandon(ctx, runnerID, site)
		return SpawnPrepared{}, err
	}
	p.shapeMessages(&prepared)
	return prepared, nil
}

func (p *spawnPrepare) resolve(
	ctx context.Context,
	prepared *SpawnPrepared,
) error {
	d, err := p.descriptors.Get(ctx, prepared.ProviderID)
	if err != nil {
		return fmt.Errorf("lifecycle: spawn runner: resolve descriptor: %w", err)
	}
	launch, err := p.launch(ctx, prepared.ThreadID, d, prepared.Input.Launch)
	if err != nil {
		return err
	}
	steps, err := launch.Steps(d)
	if err != nil {
		return err
	}
	if !prepared.Pre.MCPOn {
		d = withoutTools(d)
	}
	prepared.Descriptor, prepared.Launch, prepared.SessionSteps = d, launch, steps
	return nil
}

func (p *spawnPrepare) launch(
	ctx context.Context,
	threadID string,
	d *spawn.AliasDescriptor,
	planned *launch.SpawnLaunch,
) (
	launchValue launch.SpawnLaunch,
	err error,
) {
	if planned != nil {
		return *planned, nil
	}
	st, err := p.store.State(ctx, threadID)
	if err != nil {
		return launch.SpawnLaunch{}, fmt.Errorf("lifecycle: plan launch: %w", err)
	}
	return launch.PlanLaunch(st, d)
}

func (p *spawnPrepare) shapeMessages(
	prepared *SpawnPrepared,
) {
	chars, escape := leadingSigils(prepared.Descriptor)
	in := prepared.Input
	guarded := p.sigils.Guard(chars, escape, prepared.ThreadID, in.PromptMessage)
	prepared.PromptMessage = in.MoveNote + p.attachments.Materialize(prepared.Site.Home, prepared.ThreadID, guarded)
	prepared.Conversation = p.attachments.Materialize(prepared.Site.Home, prepared.ThreadID, in.Conversation)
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
