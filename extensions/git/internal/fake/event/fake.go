package event

import (
	"errors"
	"slices"

	"go.bytecodealliance.org/cm"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostevent "github.com/char2cs/crowbar/extensions/git/internal/host/event"
)

type Fake struct {
	faults  *fault.Fake
	emitted []Event
}

func NewEvents(faults *fault.Fake) *Fake {
	return &Fake{faults: faults}
}

func (e *Fake) Emit(
	name string,
	payload string,
) error {
	if err := e.faults.Trip(fault.CallEventsEmit); err != nil {
		return err
	}
	e.emitted = append(e.emitted, Event{Name: name, Payload: payload})
	return nil
}

func (e *Fake) Emitted() []Event {
	return slices.Clone(e.emitted)
}

func teventEncodeFault(err error) types.Error {
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindFull {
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
