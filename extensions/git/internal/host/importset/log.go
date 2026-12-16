//go:build tinygo

package importset

import (
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

func logImports() log.Imports {
	return log.Imports{
		Write:  witlog.Write,
		Status: witlog.Status,
	}
}
