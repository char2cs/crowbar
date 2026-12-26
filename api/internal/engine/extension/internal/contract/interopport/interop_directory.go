package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type InteropDirectory interface {
	Route(
		requested string,
	) (
		registry.Provision,
		error,
	)
	Uses(
		id extension.ID,
	) []string
	Catalogue() registry.Catalogue
}
