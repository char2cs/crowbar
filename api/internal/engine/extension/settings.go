package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Installed() []extension.ID {
	return e.registry.Installed()
}

func (e *Extension) Settings(
	id extension.ID,
) []registry.Setting {
	return e.registry.Settings(id)
}
