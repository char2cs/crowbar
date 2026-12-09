package fake

import "slices"

type Events struct {
	faults  *Faults
	emitted []Event
}

func NewEvents(faults *Faults) *Events {
	return &Events{faults: faults}
}

func (e *Events) Emit(
	name string,
	payload string,
) error {
	if err := e.faults.Trip(CallEventsEmit); err != nil {
		return err
	}
	e.emitted = append(e.emitted, Event{Name: name, Payload: payload})
	return nil
}

func (e *Events) Emitted() []Event {
	return slices.Clone(e.emitted)
}
