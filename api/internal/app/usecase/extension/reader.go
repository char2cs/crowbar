package extension

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry"

type Reader interface {
	Contributions() registry.Snapshot
	Catalogue() registry.Catalogue
}
