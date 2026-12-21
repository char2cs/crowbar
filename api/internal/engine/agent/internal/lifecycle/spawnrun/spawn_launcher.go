package spawnrun

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnLauncher interface {
	Run(
		ctx context.Context,
		prepared spawnflow.SpawnPrepared,
		assembled spawnflow.SpawnAssembled,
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
	plan       spawnstep.SpawnSelectionPlan
	fork       fork.SpawnFork
	recorder   record.SpawnRecorder
	abandon    abandon.SpawnAbandon
	injections spawnport.SpawnInjections
}

func NewSpawnLauncher(
	store port.Ledger,
	plan spawnstep.SpawnSelectionPlan,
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
	prepared spawnflow.SpawnPrepared,
	assembled spawnflow.SpawnAssembled,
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
	prepared spawnflow.SpawnPrepared,
	assembled spawnflow.SpawnAssembled,
) spawnflow.SpawnForkRequest {
	d := prepared.Descriptor
	plan := assembled.Plan
	return spawnflow.SpawnForkRequest{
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
		Resume: runlive.ResumeWatch{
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
	prepared spawnflow.SpawnPrepared,
) error {
	if prepared.Input.Conversation != "" {
		return bindHandingRecord(ctx, prepared.Launch, l.store, prepared.ThreadID)
	}
	return bindLaunch(ctx, prepared.Launch, l.store, prepared.ThreadID)
}

func bindLaunch(
	ctx context.Context,
	l delivery.SessionLaunch,
	store port.Ledger,
	threadID string,
) error {
	return appendLaunchRows(ctx, store, threadID, assignedRows(l))
}

func bindHandingRecord(
	ctx context.Context,
	l delivery.SessionLaunch,
	store port.Ledger,
	threadID string,
) error {
	rows := assignedRows(l)
	if l.AfterLoss {
		marker, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: session.MarkerFromRecord})
		if err != nil {
			return fmt.Errorf("lifecycle: spawn runner: from-record marker: %w", err)
		}
		rows = append(rows, marker)
	}
	return appendLaunchRows(ctx, store, threadID, rows)
}

func assignedRows(
	l delivery.SessionLaunch,
) (
	rows []ledger.Row,
) {
	if l.Assign != nil {
		rows = append(rows, *l.Assign)
	}
	return rows
}

func appendLaunchRows(
	ctx context.Context,
	store port.Ledger,
	threadID string,
	rows []ledger.Row,
) error {
	if len(rows) == 0 {
		return nil
	}
	if _, _, err := store.Append(ctx, threadID, rows...); err != nil {
		return fmt.Errorf("lifecycle: spawn runner: bind launch: %w", err)
	}
	return nil
}
