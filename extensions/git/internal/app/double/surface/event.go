package surface

import (
	"errors"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakeevent "github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"go.bytecodealliance.org/cm"
)

type teventEmitResult = cm.Result[witevents.Error, struct{}, witevents.Error]

func teventEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func EventTable(source *fakeevent.Events) event.Imports {
	return event.Imports{
		Emit: func(
			name string,
			payload witevents.JSON,
		) teventEmitResult {
			err := source.Emit(name, string(payload))
			if err == nil {
				return cm.OK[teventEmitResult](struct{}{})
			}
			return cm.Err[teventEmitResult](teventEncodeFault(err))
		},
	}
}
