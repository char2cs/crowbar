package transcript

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (r *ingester) unrecorded(
	chatID string,
	runnerID string,
) ingest.Unrecorded {
	return ingest.Unrecorded{
		Answers:   r.observing.Unrecorded(chatID, runnerID, "", delta.KindAnswer),
		Reasoning: r.observing.Unrecorded(chatID, runnerID, "", delta.KindReasoning),
		Diff:      r.observing.Unrecorded(chatID, runnerID, "", delta.KindDiff),
	}
}

func (r *ingester) publishLive(
	chatID string,
	runnerID string,
	rowDelta delta.RowDraftDelta,
) {
	if frame := r.observing.Observe(chatID, runnerID, rowDelta); frame != nil {
		r.deps.Frames.FeedDelta(chatID, *frame)
	}
}

func (r *ingester) Snapshot(
	chatID string,
	st ledger.State,
) []session.FeedDelta {
	return r.observing.Snapshot(chatID, st)
}

func (r *ingester) ExitRows(
	st ledger.State,
	chatID string,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return stop.Salvage(st, r.observing.Unrecorded(chatID, runnerID, "", delta.KindAnswer))
}

func (r *ingester) LiveDiff(
	chatID string,
	runnerID string,
) string {
	return stop.LastText(r.observing.Unrecorded(chatID, runnerID, "", delta.KindDiff), "")
}

func (r *ingester) Retire(
	ctx context.Context,
	chatID string,
	runnerID string,
) {
	r.retiring.Forget(chatID, runnerID, "")
	r.settleUnclaimed(ctx, chatID, r.releasing.ReleaseRunner(chatID, runnerID))
}

func (r *ingester) RecordTelemetry(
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
	return nil
}

func (r *ingester) ForgetTelemetry(
	ctx context.Context,
	chatID string,
) {
	r.deps.Telemetry.Forget(ctx, chatID)
}
