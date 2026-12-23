package event

import (
	"errors"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostevent "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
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

func encodeFault(err error) types.Error {
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func Table(source *Fake) hostevent.Imports {
	return hostevent.Imports{
		Release: handover.Free,
		Emit: func(
			name string,
			payload witevents.JSON,
		) cm.Result[witevents.Error, struct{}, witevents.Error] {
			err := source.Emit(name, string(payload))
			if err == nil {
				return cm.OK[cm.Result[witevents.Error, struct{}, witevents.Error]](struct{}{})
			}
			return cm.Err[cm.Result[witevents.Error, struct{}, witevents.Error]](encodeFault(err))
		},
	}
}
