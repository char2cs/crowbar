package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Contributions() registry.Snapshot {
	return e.registry.Contributions()
}
