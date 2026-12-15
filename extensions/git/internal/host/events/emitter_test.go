package event_test

import (
	"errors"
	"reflect"
	"testing"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/events"
	"go.bytecodealliance.org/cm"
)

type emitResult = cm.Result[witevents.Error, struct{}, witevents.Error]

func encodeFault(err error) types.Error {
	var fault fake.Error
	if errors.As(err, &fault) && fault.Kind == fake.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tableOf(source *fake.Events) event.Imports {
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
	source := fake.NewEvents(fake.NewFaults())
	emitter := event.New(tableOf(source))
	requireEqual(t, emitter.Emit("git.review-changed", "{\"owner\":\"a\"}"), nil)
	requireEqual(t, source.Emitted(), []fake.Event{{Name: "git.review-changed", Payload: "{\"owner\":\"a\"}"}})
}

func TestEmitMapsHostErrors(t *testing.T) {
	cases := []struct {
		name  string
		fault fake.Error
		want  guest.ErrorKind
	}{
		{"full", fake.NewError(fake.KindFull, "quota"), guest.KindFull},
		{"failed", fake.NewError(fake.KindFailed, "boom"), guest.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(fake.CallEventsEmit, tc.fault, 1)
			err := event.New(tableOf(fake.NewEvents(faults))).Emit("x", "{}")
			var failure guest.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
