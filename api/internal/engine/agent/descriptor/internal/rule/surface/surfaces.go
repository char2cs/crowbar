package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func CheckSurfaces(d *spec.Descriptor) error {
	for name, s := range d.Surfaces {
		if !surface.KnownKind(name) {
			return text.Invalid(d.ID, "surfaces[%s]: unknown surface", name)
		}
		if err := checkSurfaceChannel(d, name, s); err != nil {
			return err
		}
		if name != surface.Terminal {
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
	s surface.Spec,
) error {
	switch s.Channel {
	case wire.ChannelAPI:
		if d.Runtime.API.Protocol == "" {
			return text.Invalid(d.ID, "surfaces[%s]: channel api but runtime declares no api transport", name)
		}
	case wire.ChannelHooks:
		if d.Runtime.Hooks.Format == "" {
			return text.Invalid(d.ID, "surfaces[%s]: channel hooks but runtime declares no hooks wire", name)
		}
	default:
		return text.Invalid(d.ID, "surfaces[%s]: channel must be api or hooks, got %q", name, s.Channel)
	}
	return nil
}

func startsHereWithoutHotswap(
	d *spec.Descriptor,
	s surface.Spec,
) bool {
	if !s.StartHere || s.Channel != wire.ChannelAPI {
		return false
	}
	return !d.Runtime.Hotswap
}

func checkTerminalSurface(
	d *spec.Descriptor,
	s surface.Spec,
) error {
	hasTerminal := d.Runtime.Transport != "api" || len(d.Runtime.API.Attach) > 0
	if !hasTerminal {
		return text.Invalid(d.ID, "surfaces[terminal]: declared but descriptor has no terminal "+
			"(api transport with no attach)")
	}
	if startsHereWithoutHotswap(d, s) {
		return text.Invalid(d.ID, "surfaces[terminal]: start_here on channel api requires hotswap — "+
			"attach names a session that does not exist at birth, so a non-hotswap api terminal "+
			"is idle-only sequential handoff")
	}
	return nil
}
