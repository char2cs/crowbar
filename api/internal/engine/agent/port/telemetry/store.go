package telemetry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type Store interface {
	Set(
		ctx context.Context,
		chatID string,
		report telemetry.Telemetry,
	)
	Get(
		chatID string,
	) (
		telemetry.Telemetry,
		bool,
	)
	Forget(
		ctx context.Context,
		chatID string,
	)
}
