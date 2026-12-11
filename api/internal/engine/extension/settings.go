package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Installed() []domain.ExtensionID {
	return e.registry.Installed()
}

func (e *Extension) Settings(
	id domain.ExtensionID,
) []registry.Setting {
	return e.registry.Settings(id)
}
