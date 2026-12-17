package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type RestartPlans interface {
	SessionPinsRelay(
		d *mapping.AliasDescriptor,
	) bool
	RestartRequired(
		d *mapping.AliasDescriptor,
		launched model.Selection,
		desired model.Selection,
	) bool
}
