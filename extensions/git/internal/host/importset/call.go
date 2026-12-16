//go:build tinygo

package importset

import (
	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/host/call"
)

func callImports() call.Imports {
	return call.Imports{
		Pending:  witcalls.Pending,
		Complete: witcalls.Complete,
		List:     witcalls.List,
	}
}
