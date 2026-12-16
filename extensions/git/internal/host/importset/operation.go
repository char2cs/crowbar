//go:build tinygo

package importset

import (
	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

func operationImports() operation.Imports {
	return operation.Imports{
		Start:     witoperations.Start,
		ID:        witoperations.Operation.ID,
		SaveState: witoperations.Operation.SaveState,
		Progress:  witoperations.Operation.Progress,
		Cancelled: witoperations.Operation.Cancelled,
		Finish:    witoperations.Operation.Finish,
		Drop:      witoperations.Operation.ResourceDrop,
	}
}
