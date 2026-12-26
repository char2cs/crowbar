package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkRemember(d *spec.Descriptor) error {
	for i, r := range d.Runtime.API.Remember {
		if r.In.Empty() {
			return text.Invalid(d.ID, "runtime.api.remember[%d].in names no frame", i)
		}
		if len(r.Capture) == 0 {
			return text.Invalid(d.ID, "runtime.api.remember[%d].capture names no value", i)
		}
		if err := checkRememberCapture(d.ID, i, r.Capture); err != nil {
			return err
		}
	}
	return nil
}

func checkRememberCapture(
	id string,
	i int,
	capture map[string]string,
) error {
	for name, path := range capture {
		if !namePattern().MatchString(name) || !pathPattern().MatchString(path) {
			return text.Invalid(id, "runtime.api.remember[%d].capture[%q]: needs a plain name and a path, got %q", i, name, path)
		}
	}
	return nil
}
