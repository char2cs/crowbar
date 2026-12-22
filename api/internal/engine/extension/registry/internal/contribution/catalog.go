package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/catalog"
)

type Catalog interface {
	Enable(entry Entry) error
	Disable(id string)
	Snapshot() Snapshot
}

func NewCatalog() Catalog {
	return catalog.New()
}
