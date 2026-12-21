package settingdeclaration

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Settings interface {
	Settings(
		id extension.ID,
	) []registry.Setting
}
