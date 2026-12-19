package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkSelectionApply(d *spec.Descriptor) error {
	if dialed(d) {
		return nil
	}
	if d.Model != nil && len(d.Model.Apply) == 0 {
		return invalid(d.ID, "model.apply is empty")
	}
	if d.Effort != nil && len(d.Effort.Apply) == 0 {
		return invalid(d.ID, "effort.apply is empty")
	}
	return nil
}
