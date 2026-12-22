package read

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Contribution interface {
	Contributions() registry.Snapshot
	Settings(
		id extension.ID,
	) []registry.Setting
	SafeMode() health.SafeMode
}
