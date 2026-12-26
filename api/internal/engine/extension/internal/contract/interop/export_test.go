package interop

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
)

func NewServed(
	directory interopport.InteropDirectory,
	grants interopport.InteropGrants,
	providers interopport.InteropProviders,
) *served {
	return newServed(directory, grants, providers, func(extension.ID) {})
}
