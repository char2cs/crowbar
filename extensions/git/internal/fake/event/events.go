package event

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

type Events struct {
	faults  *fault.Faults
	emitted []Event
}

func NewEvents(faults *fault.Faults) *Events {
	return &Events{faults: faults}
}

func (e *Events) Emit(
	name string,
	payload string,
) error {
	if err := e.faults.Trip(fault.CallEventsEmit); err != nil {
		return err
	}
	e.emitted = append(e.emitted, Event{Name: name, Payload: payload})
	return nil
}

func (e *Events) Emitted() []Event {
	return slices.Clone(e.emitted)
}
