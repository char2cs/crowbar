package ingest

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (r *Ingest) unrecorded(
	chatID string,
	runnerID string,
) row.Unrecorded {
	return row.Unrecorded{
		Answers:   r.drafts.Unrecorded(chatID, runnerID, "", delta.KindAnswer),
		Reasoning: r.drafts.Unrecorded(chatID, runnerID, "", delta.KindReasoning),
		Diff:      r.drafts.Unrecorded(chatID, runnerID, "", delta.KindDiff),
	}
}

func (r *Ingest) publishLive(
	chatID string,
	runnerID string,
	delta delta.RowDraftDelta,
) {
	if frame := r.drafts.Observe(chatID, runnerID, delta); frame != nil {
		r.deps.Frames.FeedDelta(chatID, *frame)
	}
}

func (r *Ingest) Snapshot(
	chatID string,
	st ledger.State,
) []ledger.FeedDelta {
	return r.drafts.Snapshot(chatID, st)
}

func (r *Ingest) ExitRows(
	st ledger.State,
	chatID string,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return stop.Salvage(st, r.drafts.Unrecorded(chatID, runnerID, "", delta.KindAnswer))
}

func (r *Ingest) LiveDiff(
	chatID string,
	runnerID string,
) string {
	return stop.LastText(r.drafts.Unrecorded(chatID, runnerID, "", delta.KindDiff), "")
}

func (r *Ingest) Retire(
	ctx context.Context,
	chatID string,
	runnerID string,
) {
	r.drafts.Forget(chatID, runnerID, "")
	r.settleUnclaimed(ctx, chatID, r.unbound.ReleaseRunner(chatID, runnerID))
}

func (r *Ingest) RecordTelemetry(
	ctx context.Context,
	runner model.Runner,
	agent port.HookAgent,
	raw []byte,
	channel model.Channel,
) error {
	chatID, err := r.chatForRunner(ctx, runner)
	if err != nil {
		return err
	}
	report, err := agent.Telemetry.ParseTelemetry(raw, time.Now(), channel)
	if err != nil {
		return fmt.Errorf("transcript: telemetry: %w: %w", problem.ErrUnprocessable, err)
	}
	if report.Empty() {
		return nil
	}
	r.deps.Telemetry.Set(ctx, chatID, report)
	if r.deps.Surface.TelemetryOnChatSurface(ctx, chatID) {
		r.deps.Frames.Telemetry(chatID, report)
	}
	return nil
}

func (r *Ingest) ForgetTelemetry(
	ctx context.Context,
	chatID string,
) {
	r.deps.Telemetry.Forget(ctx, chatID)
	r.deps.Frames.TelemetryGone(chatID)
}

func (r *Ingest) Telemetry(
	chatID string,
) (
	model.Telemetry,
	bool,
) {
	return r.deps.Telemetry.Get(chatID)
}
