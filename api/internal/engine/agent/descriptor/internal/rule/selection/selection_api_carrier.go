package selection

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckSelectionAPICarrier(d *spec.Descriptor) error {
	if d.Runtime.Transport != "api" {
		return nil
	}
	if dialed(d) {
		return dialedCarrier(d)
	}
	if d.Model != nil && len(d.Model.APIApply) == 0 {
		return text.Invalid(d.ID, "model.api_apply is empty: an api-transport spawn can fork no process for model.apply to ride")
	}
	if d.Effort != nil && len(d.Effort.APIApply) == 0 {
		return text.Invalid(d.ID, "effort.api_apply is empty: an api-transport spawn can fork no process for effort.apply to ride")
	}
	return nil
}
