//go:build tinygo

package importset

import (
	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

func fsImports() fs.Imports {
	return fs.Imports{
		Read:   witfs.Read,
		List:   witfs.List,
		Stat:   witfs.Stat,
		Remove: witfs.Remove,
	}
}
