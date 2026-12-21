package spawnrun

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnLauncher interface {
	Run(
		ctx context.Context,
		prepared prepare.SpawnPrepared,
		assembled surface.SpawnAssembled,
	) (
		runnerID string,
		err error,
	)
	Carried(
		selection modelselection.Selection,
		d *spawn.AliasDescriptor,
		steps func(*spawn.AliasDescriptor, modelselection.Selection) []spawn.Step,
	) (
		carried modelselection.Selection,
	)
}

type spawnLauncher struct {
	store      port.Ledger
	plan       surface.SpawnSelectionPlan
	fork       fork.SpawnFork
	recorder   record.SpawnRecorder
	abandon    abandon.SpawnAbandon
	injections spawnport.SpawnInjections
}

func NewSpawnLauncher(
	store port.Ledger,
	plan surface.SpawnSelectionPlan,
	fork fork.SpawnFork,
	recorder record.SpawnRecorder,
	abandon abandon.SpawnAbandon,
	injections spawnport.SpawnInjections,
) SpawnLauncher {
	return &spawnLauncher{
		store: store, plan: plan, fork: fork, recorder: recorder, abandon: abandon, injections: injections,
	}
}

func (l *spawnLauncher) Run(
	ctx context.Context,
	prepared prepare.SpawnPrepared,
	assembled surface.SpawnAssembled,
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
	runner := model.Runner{
		ID: prepared.RunnerID, ProviderID: prepared.ProviderID, TerminalSession: terminalSessionID,
		CurrentChatID: prepared.ThreadID, LaunchModel: carried.Model, LaunchEffort: carried.Effort,
		LaunchPermissionLevel: carried.PermissionLevel,
	}
	if err = l.recorder.Record(ctx, runner, prepared.Launch.ResumeID, assembled.Staged); err != nil {
		if !errors.Is(err, spawnport.ErrProviderExitedDuringStartup) {
			l.injections.Forget(prepared.RunnerID)
		}
		return "", err
	}
	return prepared.RunnerID, nil
}

func (l *spawnLauncher) request(
	prepared prepare.SpawnPrepared,
	assembled surface.SpawnAssembled,
) fork.SpawnForkRequest {
	d := prepared.Descriptor
	plan := assembled.Plan
	return fork.SpawnForkRequest{
		RunnerID:      prepared.RunnerID,
		ProviderID:    prepared.ProviderID,
		ThreadID:      prepared.ThreadID,
		SpaceID:       prepared.Pre.Record.SpaceID,
		Site:          prepared.Site,
		Argv:          append([]string{plan.Executable}, plan.Argv...),
		Env:           plan.Env,
		PromptMessage: prepared.PromptMessage,
		ArgvSelection: l.Carried(assembled.Selection, d, l.plan.Steps),
		APISelection:  l.Carried(assembled.Selection, d, l.plan.APISteps),
		Resume: live.ResumeWatch{
			ThreadID: prepared.ThreadID, ProviderID: prepared.ProviderID,
			SessionID: prepared.Launch.ResumeID, Descriptor: d,
		},
	}
}

func (l *spawnLauncher) Carried(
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

func (l *spawnLauncher) bind(
	ctx context.Context,
	prepared prepare.SpawnPrepared,
) error {
	if prepared.Input.Conversation != "" {
		return prepared.Launch.BindHandingRecord(ctx, l.store, prepared.ThreadID)
	}
	return prepared.Launch.Bind(ctx, l.store, prepared.ThreadID)
}
