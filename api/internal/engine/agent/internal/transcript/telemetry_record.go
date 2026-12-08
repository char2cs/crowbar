package transcript

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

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
