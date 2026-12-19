package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type RestartPlans interface {
	SessionPinsRelay(
		d *mapping.AliasDescriptor,
	) bool
	RestartRequired(
		d *mapping.AliasDescriptor,
		launched selection.Selection,
		desired selection.Selection,
	) bool
}
