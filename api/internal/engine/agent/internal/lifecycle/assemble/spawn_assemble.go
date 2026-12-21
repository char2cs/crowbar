package assemble

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const levelNarrowedNote = "This chat now writes only inside its new folder: " +
	"its permission level cannot otherwise keep it out of the one it left."

type SpawnAssemble interface {
	Run(
		ctx context.Context,
		prepared spawnflow.SpawnPrepared,
	) (
		assembled spawnflow.SpawnAssembled,
		err error,
	)
}

type spawnAssemble struct {
	plan       spawnstep.SpawnSelectionPlan
	render     render.SpawnRender
	planner    launch.SpawnPlanner
	transport  apiserve.Transport
	injections spawnport.SpawnInjections
	live       table.Table[runlive.RunnerExit]
	surfaces   presence.Surfaces
	divider    workdir.RunnerDivider
	abandon    abandon.SpawnAbandon
}

func NewSpawnAssemble(
	plan spawnstep.SpawnSelectionPlan,
	render render.SpawnRender,
	planner launch.SpawnPlanner,
	transport apiserve.Transport,
	injections spawnport.SpawnInjections,
	live table.Table[runlive.RunnerExit],
	surfaces presence.Surfaces,
	divider workdir.RunnerDivider,
	abandon abandon.SpawnAbandon,
) SpawnAssemble {
	return &spawnAssemble{
		plan: plan, render: render, planner: planner, transport: transport, injections: injections,
		live: live, surfaces: surfaces, divider: divider, abandon: abandon,
	}
}

func (a *spawnAssemble) Run(
	ctx context.Context,
	prepared spawnflow.SpawnPrepared,
) (
	assembled spawnflow.SpawnAssembled,
	err error,
) {
	d := prepared.Descriptor
	selection := a.plan.Resolve(d, prepared.Pre.Selection)
	tctx, inject := a.render.Render(a.contextOf(prepared, selection))
	a.recordMove(ctx, prepared, tctx)
	steps := spawnstep.BuildSteps(prepared.SessionSteps, a.plan.Steps(d, selection), prepared.Input.FinalSteps)
	resumeContext := ""
	if inject {
		a.injections.Record(prepared.RunnerID, tctx.Context, tctx.ContextPointer)
		steps = spawnstep.BuildStepsWithContext(
			prepared.SessionSteps, a.plan.Steps(d, selection), contextSteps(prepared), prepared.Input.FinalSteps,
		)
		resumeContext = injectedOnResume(prepared, tctx)
	}
	if err = a.live.Add(model.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, CurrentChatID: prepared.ThreadID,
	}); err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return spawnflow.SpawnAssembled{}, err
	}
	a.surfaces.Set(prepared.RunnerID, spawnstep.ForSpawn(d, prepared.Pre.Record.Surface))
	attachArgv, err := a.transport.ForSurface(
		ctx, prepared.RunnerID, d, tctx, resumeContext, prepared.Pre.Record.Surface,
	)
	if err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return spawnflow.SpawnAssembled{}, refusal(err)
	}
	plan, err := a.planner.Build(ctx, d, tctx, steps, attachArgv)
	if err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return spawnflow.SpawnAssembled{}, err
	}
	return spawnflow.SpawnAssembled{
		Selection: selection, Staged: stagedSelection(prepared.Pre.Staged, selection), Template: tctx,
		AttachArgv: attachArgv, Plan: plan,
	}, nil
}

func (a *spawnAssemble) contextOf(
	prepared spawnflow.SpawnPrepared,
	selection modelselection.Selection,
) spawnsite.SpawnContext {
	d := prepared.Descriptor
	return spawnsite.SpawnContext{
		Record:          prepared.Pre.Record,
		ProviderID:      prepared.ProviderID,
		RunnerID:        prepared.RunnerID,
		TmpDir:          prepared.Site.TmpDir,
		WorkDir:         prepared.Site.WorkDir,
		LaunchSessionID: prepared.Launch.ResumeID,
		RelayID:         prepared.Launch.RelayID,
		Threads:         prepared.Pre.Threads,
		Conversation:    prepared.Conversation,
		PromptMessage:   prepared.PromptMessage,
		GapTurns:        prepared.Input.GapTurns,
		Resuming:        prepared.Input.Resuming,
		Selection:       selection,
		PermissionVars:  permissionVars(prepared, selection.PermissionLevel),
		ModelParts:      spawnstep.ModelParts(d, selection.Model),
	}
}

func permissionVars(
	prepared spawnflow.SpawnPrepared,
	level string,
) map[string]string {
	if prepared.Pre.Left {
		return spawnstep.PermissionVarsAfterLeaving(prepared.Descriptor, level)
	}
	return spawnstep.PermissionVars(prepared.Descriptor, level)
}

func (a *spawnAssemble) recordMove(
	ctx context.Context,
	prepared spawnflow.SpawnPrepared,
	tctx template.Values,
) {
	note := prepared.Input.MoveNote
	if note == "" {
		return
	}
	a.injections.Record(prepared.RunnerID, strings.TrimSpace(note))
	declared := spawnstep.PermissionVars(prepared.Descriptor, tctx.PermissionLevel)
	if !maps.Equal(declared, tctx.PermissionVars) {
		a.divider.Divide(ctx, prepared.ThreadID, session.MarkerWarning, levelNarrowedNote)
	}
}

func injectedOnResume(
	prepared spawnflow.SpawnPrepared,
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
	prepared spawnflow.SpawnPrepared,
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
	for index, step := range declared {
		steps[index] = spawn.Step{Verb: step.Verb, Args: maps.Clone(step.Args)}
	}
	return steps
}

func refusal(
	err error,
) error {
	if errors.Is(err, protocol.ErrApidriverSessionLost) {
		return fmt.Errorf("%w: %w", spawnport.ErrSpawnSessionRefused, err)
	}
	return err
}
