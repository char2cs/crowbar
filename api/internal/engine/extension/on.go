package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func (e *Extension) On(
	id domain.ExtensionID,
) bool {
	return e.registry.On(id) && e.containment.Status(id).State != containment.CrashStateCrashed
}
