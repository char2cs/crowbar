package lifecycle

import (
	"context"
	"errors"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnLauncher struct {
	store      port.Ledger
	plan       SpawnSelectionPlan
	fork       *SpawnFork
	recorder   *SpawnRecorder
	abandon    *SpawnAbandon
	injections SpawnInjections
}

func NewSpawnLauncher(
	store port.Ledger,
	plan SpawnSelectionPlan,
	fork *SpawnFork,
	recorder *SpawnRecorder,
	abandon *SpawnAbandon,
	injections SpawnInjections,
) *SpawnLauncher {
	return &SpawnLauncher{
		store: store, plan: plan, fork: fork, recorder: recorder, abandon: abandon, injections: injections,
	}
}

func (l *SpawnLauncher) Run(
	ctx context.Context,
	prepared SpawnPrepared,
	assembled SpawnAssembled,
) (
	runnerID string,
	err error,
) {
	if err = l.bind(ctx, prepared); err != nil {
		l.abandon.Abandon(ctx, prepared.RunnerID, prepared.Site)
		return "", err
	}
	terminalSessionID, carried, err := l.fork.Run(ctx, l.request(prepared, assembled), assembled.AttachArgv)
	if err != nil {
		return "", err
	}
	runner := session.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, TerminalSession: terminalSessionID,
		CurrentChatID: prepared.ThreadID, LaunchModel: carried.Model, LaunchEffort: carried.Effort,
		LaunchPermissionLevel: carried.PermissionLevel,
	}
	if err = l.recorder.Record(ctx, runner, prepared.Launch.ResumeID, assembled.Staged); err != nil {
		if !errors.Is(err, ErrProviderExitedDuringStartup) {
			l.injections.Forget(prepared.RunnerID)
		}
		return "", err
	}
	return prepared.RunnerID, nil
}

func (l *SpawnLauncher) request(
	prepared SpawnPrepared,
	assembled SpawnAssembled,
) SpawnForkRequest {
	d := prepared.Descriptor
	plan := assembled.Plan
	return SpawnForkRequest{
		RunnerID:      prepared.RunnerID,
		ProviderID:    prepared.ProviderID,
		ThreadID:      prepared.ThreadID,
		SpaceID:       prepared.Pre.Record.SpaceID,
		Site:          prepared.Site,
		Argv:          append([]string{plan.Executable}, plan.Argv...),
		Env:           plan.Env,
		PromptMessage: prepared.PromptMessage,
		ArgvSelection: l.carried(assembled.Selection, d, l.plan.Steps),
		APISelection:  l.carried(assembled.Selection, d, l.plan.APISteps),
		Resume: ResumeWatch{
			ThreadID: prepared.ThreadID, ProviderID: prepared.ProviderID,
			SessionID: prepared.Launch.ResumeID, Descriptor: d,
		},
	}
}

func (l *SpawnLauncher) carried(
	selection modelselection.Selection,
	d *spawn.AliasDescriptor,
	steps func(*spawn.AliasDescriptor, modelselection.Selection) []spawn.Step,
) (
	carried modelselection.Selection,
) {
	carried = modelselection.Selection{PermissionLevel: selection.PermissionLevel}
	if selection.Model != "" && len(steps(d, modelselection.Selection{Model: selection.Model})) > 0 {
		carried.Model = selection.Model
	}
	if selection.Effort != "" && len(steps(d, modelselection.Selection{Effort: selection.Effort})) > 0 {
		carried.Effort = selection.Effort
	}
	return carried
}

func (l *SpawnLauncher) bind(
	ctx context.Context,
	prepared SpawnPrepared,
) error {
	if prepared.Input.Conversation != "" {
		return prepared.Launch.BindHandingRecord(ctx, l.store, prepared.ThreadID)
	}
	return prepared.Launch.Bind(ctx, l.store, prepared.ThreadID)
}
