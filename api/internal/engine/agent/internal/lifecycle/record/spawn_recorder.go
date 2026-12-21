package record

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnRecorder interface {
	Record(
		ctx context.Context,
		runner model.Runner,
		resumeID string,
		staged *modelselection.Selection,
	) error
}

type spawnRecorder struct {
	store     port.Ledger
	live      table.Table[runlive.RunnerExit]
	records   spawnport.SpawnRecords
	retirer   runnerdep.TurnRetirer
	divider   workdir.RunnerDivider
	wake      SpawnTerminalWake
	selection SpawnCarriedSelection
	touch     progress.Snapshots
	teardown  abandon.SpawnTeardown
	exits     runnerdep.RunnerExits
}

func NewSpawnRecorder(
	store port.Ledger,
	live table.Table[runlive.RunnerExit],
	records spawnport.SpawnRecords,
	retirer runnerdep.TurnRetirer,
	divider workdir.RunnerDivider,
	wake SpawnTerminalWake,
	selection SpawnCarriedSelection,
	touch progress.Snapshots,
	teardown abandon.SpawnTeardown,
	exits runnerdep.RunnerExits,
) SpawnRecorder {
	return &spawnRecorder{
		store: store, live: live, records: records, retirer: retirer, divider: divider, wake: wake,
		selection: selection, touch: touch, teardown: teardown, exits: exits,
	}
}

func (r *spawnRecorder) Record(
	ctx context.Context,
	runner model.Runner,
	resumeID string,
	staged *modelselection.Selection,
) error {
	threadID := runner.CurrentChatID
	r.live.Update(runner.ID, func(live *model.Runner) {
		live.TerminalSession = runner.TerminalSession
		live.LaunchModel, live.LaunchEffort = runner.LaunchModel, runner.LaunchEffort
		live.LaunchPermissionLevel = runner.LaunchPermissionLevel
		live.StartedAt = time.Now()
	})
	if err := r.appendStarted(ctx, runner, resumeID); err != nil {
		return r.teardown.Teardown(ctx, threadID, runner.ID, runner.TerminalSession,
			fmt.Errorf("lifecycle: spawn runner: record runner: %w", err))
	}
	exitedEarly := r.live.MarkStarted(runner.ID)
	slog.InfoContext(ctx, "lifecycle: runner launched", "component", "runner", "thread", threadID)
	r.wake.Wake()
	r.recordProvider(ctx, threadID, runner.ProviderID)
	r.commitSelection(ctx, threadID, staged)
	r.touch.Touch(ctx, threadID)
	if exitedEarly {
		return startupExit(r.exits.Reconcile(context.WithoutCancel(ctx), runner.ID))
	}
	return nil
}

func (r *spawnRecorder) appendStarted(
	ctx context.Context,
	runner model.Runner,
	resumeID string,
) error {
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", modelrunner.Started{
		RunnerID: runner.ID, Provider: runner.ProviderID, TerminalSession: runner.TerminalSession,
		LaunchModel: runner.LaunchModel, LaunchEffort: runner.LaunchEffort,
		LaunchPermissionLevel: runner.LaunchPermissionLevel, ResumeSessionID: resumeID,
	})
	if err != nil {
		return err
	}
	_, _, err = r.store.Append(ctx, runner.CurrentChatID, row)
	return err
}

func startupExit(
	reason string,
) error {
	if reason == model.AgentExitResumeFailed {
		return refuseInStartup()
	}
	return spawnport.ErrProviderExitedDuringStartup
}

func (r *spawnRecorder) recordProvider(
	ctx context.Context,
	threadID string,
	providerID string,
) {
	if providerID == "" {
		return
	}
	_, err := r.records.Apply(ctx, command.SetProvider{ThreadID: threadID, ProviderID: providerID})
	if errors.Is(err, asynxModels.ErrValidation) {
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record the thread's own provider (best-effort, continuing)",
			"thread_id", threadID, "provider", providerID, "err", err)
		return
	}
	r.retirer.ForgetTelemetry(ctx, threadID)
	r.divider.Divide(ctx, threadID, session.MarkerProviderSwitched, providerID)
}

func (r *spawnRecorder) commitSelection(
	ctx context.Context,
	threadID string,
	staged *modelselection.Selection,
) {
	if staged == nil || r.holds(ctx, threadID, *staged) {
		return
	}
	if err := r.selection.Commit(ctx, threadID, staged.Model, staged.Effort); err != nil {
		slog.WarnContext(ctx, "lifecycle: commit the carried selection (best-effort, continuing)",
			"thread_id", threadID, "err", err)
	}
}

func (r *spawnRecorder) holds(
	ctx context.Context,
	threadID string,
	staged modelselection.Selection,
) bool {
	record, err := r.records.Get(ctx, threadID)
	return err == nil && record.Model == staged.Model && record.Effort == staged.Effort
}
