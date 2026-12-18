package wire

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	busyNeedsOperation = "a busy folder needs an open operation in its call"
	unknownState       = "unknown folder state"
)

func modelState(
	wired runtime.FolderState,
	operation string,
) (
	state folder.State,
	err error,
) {
	switch value := wired.(type) {
	case runtime.FolderStateReady:
		return folder.Ready(), nil
	case runtime.FolderStateBusy:
		if operation == "" {
			return folder.State{}, fault.Invalid{Reason: busyNeedsOperation}
		}
		return folder.Busy(operation), nil
	case runtime.FolderStateFailed:
		return folder.Failed(value.Value), nil
	}
	return folder.State{}, fault.Invalid{Reason: unknownState}
}

func wireState(
	state folder.State,
) (
	wired runtime.FolderState,
) {
	if state.Kind == folder.StateBusy {
		return runtime.FolderStateBusy{}
	}
	if state.Kind == folder.StateFailed {
		return runtime.FolderStateFailed{Value: state.Reason}
	}
	return runtime.FolderStateReady{}
}
