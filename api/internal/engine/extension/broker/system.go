package broker

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/zone"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

func SystemBackend() (backend secret.Backend) {
	return secret.System()
}

func DefaultLimits() (limits launch.Limits) {
	return process.DefaultLimits()
}

func NewZone(
	ctx context.Context,
	log *slog.Logger,
) (
	local zone.Zone,
	err error,
) {
	return zone.New(ctx, zone.SystemFile, log)
}
