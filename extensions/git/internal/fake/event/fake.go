package event

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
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
