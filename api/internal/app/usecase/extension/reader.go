package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Source interface {
	Contributions() registry.Snapshot
	Catalogue() registry.Catalogue
}

type Reader interface {
	Contributions() model.ContributionsView
	Catalogue() registry.Catalogue
}
