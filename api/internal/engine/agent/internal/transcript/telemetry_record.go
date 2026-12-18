package transcript

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (r *Ingest) RecordTelemetry(
	ctx context.Context,
	runner session.Runner,
	agent port.HookAgent,
	raw []byte,
	channel session.Channel,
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
	telemetry.Telemetry,
	bool,
) {
	return r.deps.Telemetry.Get(chatID)
}
