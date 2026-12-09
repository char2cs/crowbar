package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func SurfaceForSpawn(
	d *descriptor.Descriptor,
	stored string,
) string {
	if stored == "" || !d.SurfaceStartHere(stored) {
		return ""
	}
	return stored
}

func APIDrivesSurface(
	d *descriptor.Descriptor,
	surface string,
) bool {
	if surface == "" {
		return true
	}
	return d.SurfaceChannel(surface) != descriptor.ChannelHooks
}

func APIIsOnlyChannel(
	d *descriptor.Descriptor,
	stored string,
) bool {
	surface := SurfaceForSpawn(d, stored)
	if surface == "" {
		surface = model.SurfaceChat
	}
	return d.SurfaceChannel(surface) == descriptor.ChannelAPI
}
