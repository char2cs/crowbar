package selection

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckSelectionApply(d *spec.Descriptor) error {
	if dialed(d) {
		return nil
	}
	if d.Model != nil && len(d.Model.Apply) == 0 {
		return text.Invalid(d.ID, "model.apply is empty")
	}
	if d.Effort != nil && len(d.Effort.Apply) == 0 {
		return text.Invalid(d.ID, "effort.apply is empty")
	}
	return nil
}
