package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkSurfaces(d *spec.Descriptor) error {
	for name, s := range d.Surfaces {
		if !spec.KnownSurfaceKind(name) {
			return invalid(d.ID, "surfaces[%s]: unknown surface", name)
		}
		if err := checkSurfaceChannel(d, name, s); err != nil {
			return err
		}
		if name != spec.SurfaceTerminal {
			continue
		}
		if err := checkTerminalSurface(d, s); err != nil {
			return err
		}
	}
	return nil
}

func checkSurfaceChannel(
	d *spec.Descriptor,
	name string,
	s spec.SurfaceSpec,
) error {
	switch s.Channel {
	case spec.ChannelAPI:
		if d.Runtime.API.Protocol == "" {
			return invalid(d.ID, "surfaces[%s]: channel api but runtime declares no api transport", name)
		}
	case spec.ChannelHooks:
		if d.Runtime.Hooks.Format == "" {
			return invalid(d.ID, "surfaces[%s]: channel hooks but runtime declares no hooks wire", name)
		}
	default:
		return invalid(d.ID, "surfaces[%s]: channel must be api or hooks, got %q", name, s.Channel)
	}
	return nil
}

func startsHereWithoutHotswap(
	d *spec.Descriptor,
	s spec.SurfaceSpec,
) bool {
	if !s.StartHere || s.Channel != spec.ChannelAPI {
		return false
	}
	return !d.Runtime.Hotswap
}

func checkTerminalSurface(
	d *spec.Descriptor,
	s spec.SurfaceSpec,
) error {
	hasTerminal := d.Runtime.Transport != "api" || len(d.Runtime.API.Attach) > 0
	if !hasTerminal {
		return invalid(d.ID, "surfaces[terminal]: declared but descriptor has no terminal "+
			"(api transport with no attach)")
	}
	if startsHereWithoutHotswap(d, s) {
		return invalid(d.ID, "surfaces[terminal]: start_here on channel api requires hotswap — "+
			"attach names a session that does not exist at birth, so a non-hotswap api terminal "+
			"is idle-only sequential handoff")
	}
	return nil
}
