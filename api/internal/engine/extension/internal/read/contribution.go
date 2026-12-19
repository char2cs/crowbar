package read

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Contribution interface {
	Contributions() registry.Snapshot
	Settings(
		id domain.ExtensionID,
	) []registry.Setting
	SafeMode() model.SafeMode
}
