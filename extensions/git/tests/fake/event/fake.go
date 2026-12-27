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

type result = cm.Result[witevents.Error, struct{}, witevents.Error]

type Fake struct {
	faults  *fault.Fake
	emitted []Event
	spread  []Spread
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

func (e *Fake) Spread(
	name string,
	space string,
	folders []string,
) error {
	if err := e.faults.Trip(fault.CallEventsSpread); err != nil {
		return err
	}
	e.spread = append(e.spread, Spread{Name: name, Space: space, Folders: folders})
	return nil
}

func (e *Fake) TakeSpread() (taken []Spread) {
	taken, e.spread = e.spread, nil
	return taken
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
		) result {
			return answer(source.Emit(name, string(payload)))
		},
		Spread: func(
			name string,
			space string,
			folders cm.List[witevents.FolderKey],
		) result {
			keys := make([]string, 0, folders.Len())
			for _, key := range folders.Slice() {
				keys = append(keys, string(key))
			}
			return answer(source.Spread(name, space, keys))
		},
	}
}

func answer(err error) result {
	if err == nil {
		return cm.OK[result](struct{}{})
	}
	return cm.Err[result](encodeFault(err))
}
