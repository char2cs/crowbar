package setting

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Declarations interface {
	Installed() []extension.ID
	Settings(
		id extension.ID,
	) []registry.Setting
}
