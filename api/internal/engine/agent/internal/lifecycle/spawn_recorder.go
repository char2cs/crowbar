package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnRecorder struct {
	store     port.Ledger
	live      *RunnerLive
	records   SpawnRecords
	retirer   RunnerTurnRetirer
	divider   *RunnerDivider
	wake      SpawnTerminalWake
	selection SpawnCarriedSelection
	touch     phase.Snapshots
	teardown  *SpawnTeardown
	exits     RunnerExits
}

func NewSpawnRecorder(
	store port.Ledger,
	live *RunnerLive,
	records SpawnRecords,
	retirer RunnerTurnRetirer,
	divider *RunnerDivider,
	wake SpawnTerminalWake,
	selection SpawnCarriedSelection,
	touch phase.Snapshots,
	teardown *SpawnTeardown,
	exits RunnerExits,
) *SpawnRecorder {
	return &SpawnRecorder{
		store: store, live: live, records: records, retirer: retirer, divider: divider, wake: wake,
		selection: selection, touch: touch, teardown: teardown, exits: exits,
	}
}

func (r *SpawnRecorder) Record(
	ctx context.Context,
	runner session.Runner,
	resumeID string,
	staged *modelselection.Selection,
) error {
	threadID := runner.CurrentChatID
	r.live.Update(runner.ID, func(live *session.Runner) {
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

func (r *SpawnRecorder) appendStarted(
	ctx context.Context,
	runner session.Runner,
	resumeID string,
) error {
	row, err := transcript.LedgerNewRow(transcript.LedgerKindRunnerStarted, "", "", transcript.AliasLedgerRunnerStarted{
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
	if reason == exit.ResumeFailed {
		return refuseInStartup()
	}
	return ErrProviderExitedDuringStartup
}

func (r *SpawnRecorder) recordProvider(
	ctx context.Context,
	threadID string,
	providerID string,
) {
	if providerID == "" {
		return
	}
	_, err := r.records.Apply(ctx, edit.SetProvider{ThreadID: threadID, ProviderID: providerID})
	if errors.Is(err, asynxModels.ErrValidation) {
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record the thread's own provider (best-effort, continuing)",
			"thread_id", threadID, "provider", providerID, "err", err)
		return
	}
	r.retirer.ForgetTelemetry(ctx, threadID)
	r.divider.Divide(ctx, threadID, transcript.LedgerMarkerProviderSwitched, providerID)
}

func (r *SpawnRecorder) commitSelection(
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

func (r *SpawnRecorder) holds(
	ctx context.Context,
	threadID string,
	staged modelselection.Selection,
) bool {
	record, err := r.records.Get(ctx, threadID)
	return err == nil && record.Model == staged.Model && record.Effort == staged.Effort
}
