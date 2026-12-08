package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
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
		id domain.ExtensionID,
	) []string
	Catalogue() registry.Catalogue
}
