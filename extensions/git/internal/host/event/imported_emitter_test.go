package event_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	domainevent "github.com/char2cs/crowbar/extensions/git/tests/fake/event"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type emitResult = cm.Result[witevents.Error, struct{}, witevents.Error]

func encodeFault(err error) types.Error {
	var fault domainfault.Error
	if errors.As(err, &fault) && fault.Kind == domainfault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tableOf(source *domainevent.Fake) event.Imports {
	return event.Imports{
		Release: handover.Free,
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
	source := domainevent.NewEvents(domainfault.NewFaults())
	emitter := event.New(tableOf(source))
	requireEqual(t, emitter.Emit("git.review-changed", "{\"owner\":\"a\"}"), nil)
	requireEqual(t, source.Emitted(), []domainevent.Event{{Name: "git.review-changed", Payload: "{\"owner\":\"a\"}"}})
}

func TestEmitMapsHostErrors(t *testing.T) {
	cases := []struct {
		name  string
		fault domainfault.Error
		want  problem.ErrorKind
	}{
		{"full", domainfault.NewError(domainfault.KindFull, "quota"), problem.KindFull},
		{"failed", domainfault.NewError(domainfault.KindFailed, "boom"), problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(domainfault.CallEventsEmit, tc.fault, 1)
			err := event.New(tableOf(domainevent.NewEvents(faults))).Emit("x", "{}")
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
