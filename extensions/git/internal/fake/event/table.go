package event

import (
	"errors"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostevent "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"go.bytecodealliance.org/cm"
)

func teventEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func Table(source *Fake) hostevent.Imports {
	return hostevent.Imports{
		Emit: func(
			name string,
			payload witevents.JSON,
		) cm.Result[witevents.Error, struct{}, witevents.Error] {
			err := source.Emit(name, string(payload))
			if err == nil {
				return cm.OK[cm.Result[witevents.Error, struct{}, witevents.Error]](struct{}{})
			}
			return cm.Err[cm.Result[witevents.Error, struct{}, witevents.Error]](teventEncodeFault(err))
		},
	}
}
