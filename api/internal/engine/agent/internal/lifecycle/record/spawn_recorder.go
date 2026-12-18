package record

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnRecorder struct {
	Store     port.Ledger
	Live      *live.RunnerLive
	Records   spawnport.SpawnRecords
	retirer   runner.TurnRetirer
	divider   *workdir.RunnerDivider
	Wake      SpawnTerminalWake
	selection SpawnCarriedSelection
	touch     thread.LiveSnapshots
	teardown  *abandon.SpawnTeardown
	Exits     live.RunnerExits
}

func NewSpawnRecorder(
	store port.Ledger,
	live *live.RunnerLive,
	records spawnport.SpawnRecords,
	retirer runner.TurnRetirer,
	divider *workdir.RunnerDivider,
	wake SpawnTerminalWake,
	selection SpawnCarriedSelection,
	touch thread.LiveSnapshots,
	teardown *abandon.SpawnTeardown,
	exits live.RunnerExits,
) *SpawnRecorder {
	return &SpawnRecorder{
		Store: store, Live: live, Records: records, retirer: retirer, divider: divider, Wake: wake,
		selection: selection, touch: touch, teardown: teardown, Exits: exits,
	}
}

func (r *SpawnRecorder) Record(
	ctx context.Context,
	runner model.Runner,
	resumeID string,
	staged *model.Selection,
) error {
	threadID := runner.CurrentChatID
	r.Live.Update(runner.ID, func(live *model.Runner) {
		live.TerminalSession = runner.TerminalSession
		live.LaunchModel, live.LaunchEffort = runner.LaunchModel, runner.LaunchEffort
		live.LaunchPermissionLevel = runner.LaunchPermissionLevel
		live.StartedAt = time.Now()
	})
	if err := r.appendStarted(ctx, runner, resumeID); err != nil {
		return r.teardown.Teardown(ctx, threadID, runner.ID, runner.TerminalSession,
			fmt.Errorf("lifecycle: spawn runner: record runner: %w", err))
	}
	exitedEarly := r.Live.MarkStarted(runner.ID)
	slog.InfoContext(ctx, "lifecycle: runner launched", "component", "runner", "thread", threadID)
	r.Wake.Wake()
	r.recordProvider(ctx, threadID, runner.ProviderID)
	r.commitSelection(ctx, threadID, staged)
	r.touch.Touch(ctx, threadID)
	if exitedEarly {
		return startupExit(r.Exits.Reconcile(context.WithoutCancel(ctx), runner.ID))
	}
	return nil
}

func (r *SpawnRecorder) appendStarted(
	ctx context.Context,
	runner model.Runner,
	resumeID string,
) error {
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{
		RunnerID: runner.ID, Provider: runner.ProviderID, TerminalSession: runner.TerminalSession,
		LaunchModel: runner.LaunchModel, LaunchEffort: runner.LaunchEffort,
		LaunchPermissionLevel: runner.LaunchPermissionLevel, ResumeSessionID: resumeID,
	})
	if err != nil {
		return err
	}
	_, _, err = r.Store.Append(ctx, runner.CurrentChatID, row)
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

func (r *SpawnRecorder) recordProvider(
	ctx context.Context,
	threadID string,
	providerID string,
) {
	if providerID == "" {
		return
	}
	_, err := r.Records.Apply(ctx, thread.RecordSetProvider{ThreadID: threadID, ProviderID: providerID})
	if errors.Is(err, asynxModels.ErrValidation) {
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record the thread's own provider (best-effort, continuing)",
			"thread_id", threadID, "provider", providerID, "err", err)
		return
	}
	r.retirer.ForgetTelemetry(ctx, threadID)
	r.divider.Divide(ctx, threadID, ledger.MarkerProviderSwitched, providerID)
}

func (r *SpawnRecorder) commitSelection(
	ctx context.Context,
	threadID string,
	staged *model.Selection,
) {
	if staged == nil || r.holds(ctx, threadID, *staged) {
		return
	}
	if err := r.selection.Commit(ctx, threadID, staged.Model, staged.Effort); err != nil {
		slog.WarnContext(ctx, "lifecycle: commit the carried selection (best-effort, continuing)",
			"thread_id", threadID, "err", err)
	}
}

func (r *SpawnRecorder) holds(
	ctx context.Context,
	threadID string,
	staged model.Selection,
) bool {
	record, err := r.Records.Get(ctx, threadID)
	return err == nil && record.Model == staged.Model && record.Effort == staged.Effort
}
