package assemble

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const levelNarrowedNote = "This chat now writes only inside its new folder: " +
	"its permission level cannot otherwise keep it out of the one it left."

type assembling struct {
	plan       step.SelectionPlan
	render     func(in environment.Context) (template.Values, bool)
	buildPlan  func(d *spawn.AliasDescriptor, tctx template.Values, steps []spawn.Step, attachArgv []string) (*modelspawn.Plan, error)
	transport  Transport
	inject     func(ctx context.Context, req mcpinject.Request) (mcpinject.Injection, error)
	injections supplier.Injections
	live       table.Table[runnerexit.Exit]
	require    func(ctx context.Context, providerID string) error
	surfaces   presence.Surfaces
	divide     func(ctx context.Context, threadID, kind, detail string)
	abandon    func(ctx context.Context, runnerID string, site environment.Paths)
}

func NewAssemble(
	deps Deps,
) Assemble {
	return &assembling{
		plan: deps.Plan, render: deps.Render, buildPlan: deps.BuildPlan, transport: deps.Transport, inject: deps.Inject, injections: deps.Injections,
		live: deps.Live, require: deps.Require, surfaces: deps.Surfaces, divide: deps.Divide, abandon: deps.Abandon,
	}
}

func (a *assembling) Run(
	ctx context.Context,
	prepared flow.Prepared,
) (
	assembled flow.Assembled,
	err error,
) {
	d := prepared.Descriptor
	selection := a.plan.Resolve(d, prepared.Pre.Selection)
	tctx, inject := a.render(a.contextOf(prepared, selection))
	a.recordMove(ctx, prepared, tctx)
	steps := step.BuildSteps(prepared.SessionSteps, a.plan.Steps(d, selection), prepared.Input.FinalSteps)
	resumeContext := ""
	if inject {
		a.injections.Record(prepared.RunnerID, tctx.Context, tctx.ContextPointer)
		steps = step.BuildStepsWithContext(
			prepared.SessionSteps, a.plan.Steps(d, selection), contextSteps(prepared), prepared.Input.FinalSteps,
		)
		resumeContext = injectedOnResume(prepared, tctx)
	}
	if err = a.live.Add(model.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, CurrentChatID: prepared.ThreadID,
	}); err != nil {
		a.abandon(ctx, prepared.RunnerID, prepared.Site)
		return flow.Assembled{}, err
	}
	if err = a.require(ctx, prepared.ProviderID); err != nil {
		a.abandon(ctx, prepared.RunnerID, prepared.Site)
		return flow.Assembled{}, err
	}
	a.surfaces.Set(prepared.RunnerID, step.ForSpawn(d, prepared.Pre.Record.Surface))
	tctx.Tools, err = a.inject(ctx, toolsRequest(tctx))
	if err != nil {
		a.abandon(ctx, prepared.RunnerID, prepared.Site)
		return flow.Assembled{}, fmt.Errorf("lifecycle: spawn runner: inject mcp: %w", err)
	}
	attachArgv, err := a.transport.ForSurface(
		ctx, prepared.RunnerID, d, tctx, resumeContext, prepared.Pre.Record.Surface,
	)
	if err != nil {
		a.abandon(ctx, prepared.RunnerID, prepared.Site)
		return flow.Assembled{}, refusal(err)
	}
	plan, err := a.buildPlan(d, tctx, steps, attachArgv)
	if err != nil {
		a.abandon(ctx, prepared.RunnerID, prepared.Site)
		return flow.Assembled{}, err
	}
	return flow.Assembled{
		Selection: selection, Staged: stagedSelection(prepared.Pre.Staged, selection), Template: tctx,
		AttachArgv: attachArgv, Plan: plan,
	}, nil
}

func toolsRequest(
	tctx template.Values,
) mcpinject.Request {
	return mcpinject.Request{
		RunnerID:    tctx.Segid,
		ProviderID:  tctx.Provider,
		TmpDir:      tctx.Tmp,
		RelayID:     tctx.RelayID,
		RelayDir:    tctx.RelayDir,
		CrowbarBin:  tctx.CrowbarBin,
		CrowbarHome: tctx.CrowbarHome,
		DaemonHost:  tctx.DaemonHost,
	}
}

func (a *assembling) contextOf(
	prepared flow.Prepared,
	selection modelselection.Selection,
) environment.Context {
	d := prepared.Descriptor
	return environment.Context{
		Record:          prepared.Pre.Record,
		ProviderID:      prepared.ProviderID,
		RunnerID:        prepared.RunnerID,
		TmpDir:          prepared.Site.TmpDir,
		WorkDir:         prepared.Site.WorkDir,
		LaunchSessionID: prepared.Launch.ResumeID,
		RelayID:         prepared.Launch.RelayID,
		Tools:           prepared.Pre.MCPOn && d.MCPWire.Supported(),
		Threads:         prepared.Pre.Threads,
		Conversation:    prepared.Conversation,
		PromptMessage:   prepared.PromptMessage,
		GapTurns:        prepared.Input.GapTurns,
		Resuming:        prepared.Input.Resuming,
		Selection:       selection,
		PermissionVars:  permissionVars(prepared, selection.PermissionLevel),
		ModelParts:      step.ModelParts(d, selection.Model),
	}
}

func permissionVars(
	prepared flow.Prepared,
	level string,
) map[string]string {
	if prepared.Pre.Left {
		return step.PermissionVarsAfterLeaving(prepared.Descriptor, level)
	}
	return step.PermissionVars(prepared.Descriptor, level)
}

func (a *assembling) recordMove(
	ctx context.Context,
	prepared flow.Prepared,
	tctx template.Values,
) {
	note := prepared.Input.MoveNote
	if note == "" {
		return
	}
	a.injections.Record(prepared.RunnerID, strings.TrimSpace(note))
	declared := step.PermissionVars(prepared.Descriptor, tctx.PermissionLevel)
	if !maps.Equal(declared, tctx.PermissionVars) {
		a.divide(ctx, prepared.ThreadID, session.MarkerWarning, levelNarrowedNote)
	}
}

func injectedOnResume(
	prepared flow.Prepared,
	tctx template.Values,
) string {
	if !prepared.Input.Resuming {
		return ""
	}
	return tctx.Context
}

func stagedSelection(
	staged *modelselection.Selection,
	resolved modelselection.Selection,
) *modelselection.Selection {
	if staged == nil {
		return nil
	}
	return &modelselection.Selection{Model: resolved.Model, Effort: resolved.Effort}
}

func contextSteps(
	prepared flow.Prepared,
) []spawn.Step {
	if prepared.Input.Resuming {
		return declaredSteps(prepared.Descriptor.ResumeContextInject)
	}
	return declaredSteps(prepared.Descriptor.ContextInject)
}

func declaredSteps(
	declared []spawn.AliasDescriptorInjectStep,
) (
	steps []spawn.Step,
) {
	steps = make([]spawn.Step, len(declared))
	for index, declaredStep := range declared {
		steps[index] = spawn.Step{Verb: declaredStep.Verb, Args: maps.Clone(declaredStep.Args)}
	}
	return steps
}

func refusal(
	err error,
) error {
	if errors.Is(err, protocol.ErrApidriverSessionLost) {
		return fmt.Errorf("%w: %w", supplier.ErrSessionRefused, err)
	}
	return err
}
