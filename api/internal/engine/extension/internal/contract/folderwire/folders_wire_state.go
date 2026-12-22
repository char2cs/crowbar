package folderwire

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	busyNeedsOperation = "a busy folder needs an open operation in its call"
	unknownState       = "unknown folder state"
)

func modelState(
	wired wittypes.FolderState,
	operation string,
) (
	state folder.State,
	err error,
) {
	switch value := wired.(type) {
	case wittypes.FolderStateReady:
		return folder.Ready(), nil
	case wittypes.FolderStateBusy:
		if operation == "" {
			return folder.State{}, fault.Invalid{Reason: busyNeedsOperation}
		}
		return folder.Busy(operation), nil
	case wittypes.FolderStateFailed:
		return folder.Failed(value.Value), nil
	}
	return folder.State{}, fault.Invalid{Reason: unknownState}
}

func wireState(
	state folder.State,
) (
	wired wittypes.FolderState,
) {
	if state.Kind == folder.StateBusy {
		return wittypes.FolderStateBusy{}
	}
	if state.Kind == folder.StateFailed {
		return wittypes.FolderStateFailed{Value: state.Reason}
	}
	return wittypes.FolderStateReady{}
}
