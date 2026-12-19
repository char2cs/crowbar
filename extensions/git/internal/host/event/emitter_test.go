package event_test

import (
	"errors"
	"reflect"
	"testing"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakeevent "github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	"go.bytecodealliance.org/cm"
)

type emitResult = cm.Result[witevents.Error, struct{}, witevents.Error]

func encodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tableOf(source *fakeevent.Events) event.Imports {
	return event.Imports{
		Emit: func(
			name string,
			payload witevents.JSON,
		) emitResult {
			err := source.Emit(name, string(payload))
			if err == nil {
				return cm.OK[emitResult](struct{}{})
			}
			return cm.Err[emitResult](encodeFault(err))
		},
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestEmitDeliversNameAndPayload(t *testing.T) {
	source := fakeevent.NewEvents(fakefault.NewFaults())
	emitter := event.New(tableOf(source))
	requireEqual(t, emitter.Emit("git.review-changed", "{\"owner\":\"a\"}"), nil)
	requireEqual(t, source.Emitted(), []fakeevent.Event{{Name: "git.review-changed", Payload: "{\"owner\":\"a\"}"}})
}

func TestEmitMapsHostErrors(t *testing.T) {
	cases := []struct {
		name  string
		fault fakefault.Error
		want  guest.ErrorKind
	}{
		{"full", fakefault.NewError(fakefault.KindFull, "quota"), guest.KindFull},
		{"failed", fakefault.NewError(fakefault.KindFailed, "boom"), guest.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fakefault.NewFaults()
			faults.Inject(fakefault.CallEventsEmit, tc.fault, 1)
			err := event.New(tableOf(fakeevent.NewEvents(faults))).Emit("x", "{}")
			var failure guest.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
