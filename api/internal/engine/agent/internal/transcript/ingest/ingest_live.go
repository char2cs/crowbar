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

func (r *ingest) unrecorded(
	chatID string,
	runnerID string,
) row.Unrecorded {
	return row.Unrecorded{
		Answers:   r.observing.Unrecorded(chatID, runnerID, "", delta.KindAnswer),
		Reasoning: r.observing.Unrecorded(chatID, runnerID, "", delta.KindReasoning),
		Diff:      r.observing.Unrecorded(chatID, runnerID, "", delta.KindDiff),
	}
}

func (r *ingest) publishLive(
	chatID string,
	runnerID string,
	delta delta.RowDraftDelta,
) {
	if frame := r.observing.Observe(chatID, runnerID, delta); frame != nil {
		r.deps.Frames.FeedDelta(chatID, *frame)
	}
}

func (r *ingest) Snapshot(
	chatID string,
	st ledger.State,
) []ledger.FeedDelta {
	return r.observing.Snapshot(chatID, st)
}

func (r *ingest) ExitRows(
	st ledger.State,
	chatID string,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return stop.Salvage(st, r.observing.Unrecorded(chatID, runnerID, "", delta.KindAnswer))
}

func (r *ingest) LiveDiff(
	chatID string,
	runnerID string,
) string {
	return stop.LastText(r.observing.Unrecorded(chatID, runnerID, "", delta.KindDiff), "")
}

func (r *ingest) Retire(
	ctx context.Context,
	chatID string,
	runnerID string,
) {
	r.retiring.Forget(chatID, runnerID, "")
	r.settleUnclaimed(ctx, chatID, r.releasing.ReleaseRunner(chatID, runnerID))
}

func (r *ingest) RecordTelemetry(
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

func (r *ingest) ForgetTelemetry(
	ctx context.Context,
	chatID string,
) {
	r.deps.Telemetry.Forget(ctx, chatID)
	r.deps.Frames.TelemetryGone(chatID)
}

func (r *ingest) Telemetry(
	chatID string,
) (
	model.Telemetry,
	bool,
) {
	return r.deps.Telemetry.Get(chatID)
}
