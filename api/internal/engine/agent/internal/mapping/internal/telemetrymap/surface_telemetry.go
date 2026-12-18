package telemetrymap

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type SurfaceTelemetry func(
	d *descriptor.Descriptor,
	surface string,
) bool

func (f SurfaceTelemetry) TelemetryOnSurface(
	d *descriptor.Descriptor,
	surface string,
) bool {
	return f(d, surface)
}

func TelemetryOnSurface(
	d *descriptor.Descriptor,
	surface string,
) bool {
	return NewTelemetryChannel(d).OnSurface(surface)
}
