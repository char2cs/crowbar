package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type FrameSink interface {
	FeedDelta(
		chatID string,
		delta ledger.FeedDelta,
	)
	Telemetry(
		chatID string,
		report model.Telemetry,
	)
	TelemetryGone(
		chatID string,
	)
}
