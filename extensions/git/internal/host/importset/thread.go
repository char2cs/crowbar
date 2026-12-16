//go:build tinygo

package importset

import (
	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

func threadImports() thread.Imports {
	return thread.Imports{
		Create: witthreads.Create,
		List:   witthreads.List,
		Move:   witthreads.Move,
		Get:    witthreads.Get,
		Post:   witthreads.Post,
		Delete: witthreads.Delete,
	}
}
