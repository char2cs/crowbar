package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func SurfaceForSpawn(
	d *spawn.AliasDescriptor,
	stored string,
) string {
	if stored == "" || !d.SurfaceStartHere(stored) {
		return ""
	}
	return stored
}

func APIDrivesSurface(
	d *spawn.AliasDescriptor,
	surface string,
) bool {
	if surface == "" {
		return true
	}
	return d.SurfaceChannel(surface) != spawn.DescriptorChannelHooks
}

func APIIsOnlyChannel(
	d *spawn.AliasDescriptor,
	stored string,
) bool {
	surface := SurfaceForSpawn(d, stored)
	if surface == "" {
		surface = session.SurfaceChat
	}
	return d.SurfaceChannel(surface) == spawn.DescriptorChannelAPI
}
