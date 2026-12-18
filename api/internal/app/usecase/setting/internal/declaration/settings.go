package declaration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Settings interface {
	Settings(
		id domain.ExtensionID,
	) []registry.Setting
}
