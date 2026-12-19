package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkEventSurfaces(d *spec.Descriptor) error {
	for name, e := range d.Events {
		if err := checkEventSurfaceNames(d, name, e); err != nil {
			return err
		}
	}
	return nil
}

func checkEventSurfaceNames(
	d *spec.Descriptor,
	name string,
	e spec.EventSpec,
) error {
	for _, s := range e.Surfaces {
		if !spec.KnownSurfaceKind(s) {
			return invalid(d.ID, "events[%s].surfaces: unknown surface %q", name, s)
		}
	}
	return nil
}
