package fake

import (
	"math"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	fakefault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
)

type operationHarness struct {
	host  *Host
	drops map[witoperations.Operation]int
}

func (h *operationHarness) imports() operation.Imports {
	return operation.Imports{
		Release: handover.Free,
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error] {
			var folderKey *string
			if held := folder.Some(); held != nil {
				key := string(*held)
				folderKey = &key
			}
			_, err := h.host.Operations.Start(kind, label, folderKey, thread.Some())
			if err != nil {
				return cm.Err[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](fakefault.Wire(err))
			}
			return cm.OK[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](witoperations.Operation(min(len(h.host.Operations.Started()), math.MaxInt32)))
		},
		ID: func(handle witoperations.Operation) string {
			return h.operation(handle).ID()
		},
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			h.operation(handle).SaveState(string(state))
		},
		Progress: func(
			handle witoperations.Operation,
			percent cm.Option[uint8],
			text string,
		) {
			h.operation(handle).Progress(percent.Some(), text)
		},
		Cancelled: func(handle witoperations.Operation) bool {
			return h.operation(handle).Cancelled()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) cm.Result[types.Error, struct{}, types.Error] {
			err := h.operation(handle).Finish(toFakeOutcome(outcome))
			if err != nil {
				return cm.Err[cm.Result[types.Error, struct{}, types.Error]](fakefault.Wire(err))
			}
			return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {
			h.drops[handle]++
		},
	}
}

func (h *operationHarness) operation(handle witoperations.Operation) *fakeoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func toFakeOutcome(outcome witoperations.Outcome) fakeoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fakeoperation.Outcome{Succeeded: false, Text: *failed}
	}
	note := outcome.Succeeded().Some()
	if note == nil {
		return fakeoperation.Outcome{Succeeded: true}
	}
	return fakeoperation.Outcome{Succeeded: true, Text: *note}
}

func OperationTable(host *Host) operation.Imports {
	harness := &operationHarness{host: host, drops: map[witoperations.Operation]int{}}
	return harness.imports()
}
