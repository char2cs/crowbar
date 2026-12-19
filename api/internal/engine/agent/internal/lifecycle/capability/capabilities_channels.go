package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type CapabilitiesChannels interface {
	TelemetryOnSurface(
		d *spawn.AliasDescriptor,
		surface string,
	) bool
}
