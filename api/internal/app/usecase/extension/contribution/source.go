package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type Source interface {
	Contributions() registry.Snapshot
	Catalogue() registry.Catalogue
	SafeMode() shape.SafeMode
}
