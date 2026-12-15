package operation

import (
	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type Imports struct {
	Start func(
		kind string,
		label string,
		folder cm.Option[types.FolderKey],
		thread cm.Option[string],
	) cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	ID        func(handle witoperations.Operation) string
	SaveState func(
		handle witoperations.Operation,
		state types.JSON,
	)
	Progress func(
		handle witoperations.Operation,
		percent cm.Option[uint8],
		text string,
	)
	Cancelled func(handle witoperations.Operation) bool
	Finish    func(
		handle witoperations.Operation,
		outcome witoperations.Outcome,
	) cm.Result[types.Error, struct{}, types.Error]
	Drop func(handle witoperations.Operation)
}
