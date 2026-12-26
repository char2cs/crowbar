package vocabulary

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
)

func CheckEventSurfaces(d *spec.Descriptor) error {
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
	e event.Spec,
) error {
	for _, s := range e.Surfaces {
		if !surface.KnownKind(s) {
			return text.Invalid(d.ID, "events[%s].surfaces: unknown surface %q", name, s)
		}
	}
	return nil
}
