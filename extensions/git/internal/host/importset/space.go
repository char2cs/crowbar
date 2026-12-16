//go:build tinygo

package importset

import (
	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

func spaceImports() space.Imports {
	return space.Imports{
		Get:  witspaces.Get,
		List: witspaces.List,
	}
}
