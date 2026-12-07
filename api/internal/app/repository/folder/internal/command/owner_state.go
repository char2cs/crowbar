package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func normalized(
	state folder.State,
) (
	folder.State,
	error,
) {
	switch state.Kind {
	case folder.StateReady:
		return folder.Ready(), nil
	case folder.StateBusy:
		return busyState(state)
	case folder.StateFailed:
		return folder.Failed(state.Reason), nil
	default:
		return folder.State{}, fmt.Errorf("%w: %q", ErrUnknownState, state.Kind)
	}
}

func busyState(
	state folder.State,
) (
	folder.State,
	error,
) {
	if state.Operation == "" {
		return folder.State{}, ErrBusyWithoutOperation
	}
	return folder.Busy(state.Operation), nil
}
