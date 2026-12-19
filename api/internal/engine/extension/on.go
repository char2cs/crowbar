package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func (e *Extension) On(
	id extension.ID,
) bool {
	return e.registry.On(id) && e.containment.Status(id).State != containment.CrashStateCrashed
}
