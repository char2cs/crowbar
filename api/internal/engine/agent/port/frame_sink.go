package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type FrameSink interface {
	FeedDelta(
		chatID string,
		delta ledger.FeedDelta,
	)
	Telemetry(
		chatID string,
		report telemetry.Telemetry,
	)
	TelemetryGone(
		chatID string,
	)
}
