package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	busyNeedsOperation = "a busy folder needs an open operation in its call"
	unknownState       = "unknown folder state"
)

func modelState(
	wired wit.FolderState,
	operation string,
) (
	state folder.State,
	err error,
) {
	switch value := wired.(type) {
	case wit.FolderStateReady:
		return folder.Ready(), nil
	case wit.FolderStateBusy:
		if operation == "" {
			return folder.State{}, model.Invalid{Reason: busyNeedsOperation}
		}
		return folder.Busy(operation), nil
	case wit.FolderStateFailed:
		return folder.Failed(value.Value), nil
	}
	return folder.State{}, model.Invalid{Reason: unknownState}
}

func wireState(
	state folder.State,
) (
	wired wit.FolderState,
) {
	if state.Kind == folder.StateBusy {
		return wit.FolderStateBusy{}
	}
	if state.Kind == folder.StateFailed {
		return wit.FolderStateFailed{Value: state.Reason}
	}
	return wit.FolderStateReady{}
}
