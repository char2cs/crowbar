package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Catalogues interface {
	Catalogue() registry.Catalogue
}
