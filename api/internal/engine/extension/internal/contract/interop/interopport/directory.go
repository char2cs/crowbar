package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Directory interface {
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
