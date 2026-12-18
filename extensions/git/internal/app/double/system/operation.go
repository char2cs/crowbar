package system

import (
	"errors"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"go.bytecodealliance.org/cm"
)

type (
	toperationStartResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	toperationUnitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type toperationHarness struct {
	host  *fake.Host
	drops map[witoperations.Operation]int
}

func (h *toperationHarness) imports() operation.Imports {
	return operation.Imports{
		Start: func(
			kind string,
			label string,
			folder cm.Option[types.FolderKey],
			thread cm.Option[string],
		) toperationStartResult {
			var folderKey *string
			if held := folder.Some(); held != nil {
				key := string(*held)
				folderKey = &key
			}
			_, err := h.host.Operations.Start(kind, label, folderKey, thread.Some())
			if err != nil {
				return cm.Err[toperationStartResult](toperationToBindingError(err))
			}
			return cm.OK[toperationStartResult](witoperations.Operation(len(h.host.Operations.Started())))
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
		) toperationUnitResult {
			err := h.operation(handle).Finish(toperationToFakeOutcome(outcome))
			if err != nil {
				return cm.Err[toperationUnitResult](toperationToBindingError(err))
			}
			return cm.OK[toperationUnitResult](struct{}{})
		},
		Drop: func(handle witoperations.Operation) {
			h.drops[handle]++
		},
	}
}

func (h *toperationHarness) operation(handle witoperations.Operation) *fakeoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func toperationToFakeOutcome(outcome witoperations.Outcome) fakeoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fakeoperation.Outcome{Succeeded: false, Text: *failed}
	}
	note := outcome.Succeeded().Some()
	if note == nil {
		return fakeoperation.Outcome{Succeeded: true}
	}
	return fakeoperation.Outcome{Succeeded: true, Text: *note}
}

func toperationToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func OperationTable(host *fake.Host) operation.Imports {
	harness := &toperationHarness{host: host, drops: map[witoperations.Operation]int{}}
	return harness.imports()
}
