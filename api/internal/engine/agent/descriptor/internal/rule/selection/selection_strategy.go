package selection

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
)

func CheckSelectionStrategy(d *spec.Descriptor) error {
	if d.Model != nil && d.Model.Strategy != prompt.DeliveryRestartTUI {
		return text.Invalid(d.ID, "model.strategy must be %q, got %q",
			prompt.DeliveryRestartTUI, d.Model.Strategy)
	}
	if d.Effort != nil && d.Effort.Strategy != prompt.DeliveryRestartTUI {
		return text.Invalid(d.ID, "effort.strategy must be %q, got %q",
			prompt.DeliveryRestartTUI, d.Effort.Strategy)
	}
	return nil
}
