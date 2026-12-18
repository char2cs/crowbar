package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const levelNarrowedNote = "This chat now writes only inside its new folder: " +
	"its permission level cannot otherwise keep it out of the one it left."

type SpawnAssemble struct {
	plan       SpawnSelectionPlan
	render     *SpawnRender
	planner    *SpawnPlanner
	transport  *ApiserveTransport
	injections SpawnInjections
	live       *RunnerLive
	surfaces   *surface.Surfaces
	divider    *RunnerDivider
	abandon    *SpawnAbandon
}

func NewSpawnAssemble(
	plan SpawnSelectionPlan,
	render *SpawnRender,
	planner *SpawnPlanner,
	transport *ApiserveTransport,
	injections SpawnInjections,
	live *RunnerLive,
	surfaces *surface.Surfaces,
	divider *RunnerDivider,
	abandon *SpawnAbandon,
) *SpawnAssemble {
	return &SpawnAssemble{
		plan: plan, render: render, planner: planner, transport: transport, injections: injections,
		live: live, surfaces: surfaces, divider: divider, abandon: abandon,
	}
}

func (a *SpawnAssemble) Run(
	ctx context.Context,
	prepared SpawnPrepared,
) (
	assembled SpawnAssembled,
	err error,
) {
	d := prepared.Descriptor
	selection := a.plan.Resolve(d, prepared.Pre.Selection)
	tctx, inject := a.render.Render(a.contextOf(prepared, selection))
	a.recordMove(ctx, prepared, tctx)
	steps := BuildSteps(prepared.SessionSteps, a.plan.Steps(d, selection), prepared.Input.FinalSteps)
	resumeContext := ""
	if inject {
		a.injections.Record(prepared.RunnerID, tctx.Context, tctx.ContextPointer)
		steps = BuildStepsWithContext(
			prepared.SessionSteps, a.plan.Steps(d, selection), contextSteps(prepared), prepared.Input.FinalSteps,
		)
		resumeContext = injectedOnResume(prepared, tctx)
	}
	if err = a.live.Add(session.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, CurrentChatID: prepared.ThreadID,
	}); err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return SpawnAssembled{}, err
	}
	a.surfaces.Set(prepared.RunnerID, SurfaceForSpawn(d, prepared.Pre.Record.Surface))
	attachArgv, err := a.transport.ForSurface(
		ctx, prepared.RunnerID, d, tctx, resumeContext, prepared.Pre.Record.Surface,
	)
	if err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return SpawnAssembled{}, refusal(err)
	}
	plan, err := a.planner.Build(ctx, d, tctx, steps, attachArgv)
	if err != nil {
		a.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return SpawnAssembled{}, err
	}
	return SpawnAssembled{
		Selection: selection, Staged: stagedSelection(prepared.Pre.Staged, selection), Template: tctx,
		AttachArgv: attachArgv, Plan: plan,
	}, nil
}

func (a *SpawnAssemble) contextOf(
	prepared SpawnPrepared,
	selection modelselection.Selection,
) SpawnContext {
	d := prepared.Descriptor
	return SpawnContext{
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
		ModelParts:      ModelParts(d, selection.Model),
	}
}

func permissionVars(
	prepared SpawnPrepared,
	level string,
) map[string]string {
	if prepared.Pre.Left {
		return PermissionVarsAfterLeaving(prepared.Descriptor, level)
	}
	return PermissionVars(prepared.Descriptor, level)
}

func (a *SpawnAssemble) recordMove(
	ctx context.Context,
	prepared SpawnPrepared,
	tctx template.Ctx,
) {
	note := prepared.Input.MoveNote
	if note == "" {
		return
	}
	a.injections.Record(prepared.RunnerID, strings.TrimSpace(note))
	declared := PermissionVars(prepared.Descriptor, tctx.PermissionLevel)
	if !maps.Equal(declared, tctx.PermissionVars) {
		a.divider.Divide(ctx, prepared.ThreadID, transcript.LedgerMarkerWarning, levelNarrowedNote)
	}
}

func injectedOnResume(
	prepared SpawnPrepared,
	tctx template.Ctx,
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
	prepared SpawnPrepared,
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
		return fmt.Errorf("%w: %w", ErrSpawnSessionRefused, err)
	}
	return err
}
