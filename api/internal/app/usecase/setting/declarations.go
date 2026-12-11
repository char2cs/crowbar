package setting

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Declarations interface {
	Installed() []domain.ExtensionID
	Settings(
		id domain.ExtensionID,
	) []registry.Setting
}
