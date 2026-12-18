package contribution

import (
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Source interface {
	Contributions() registry.Snapshot
	Catalogue() registry.Catalogue
	SafeMode() engine.SafeMode
}
