package event_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	event "github.com/char2cs/crowbar/extensions/git/internal/host/event"
	domainevent "github.com/char2cs/crowbar/extensions/git/tests/fake/event"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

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
	emitter := event.New(domainevent.Table(source))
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
			err := event.New(domainevent.Table(domainevent.NewEvents(faults))).Emit("x", "{}")
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}

func TestSpreadHandsEveryFolderToTheHostInOneCall(t *testing.T) {
	source := domainevent.NewEvents(domainfault.NewFaults())
	spreader := event.NewSpreader(domainevent.Table(source))
	requireEqual(t, spreader.Spread("fs.changed", "s1", []string{"repo:/a", "repo:/b"}), nil)
	requireEqual(t, spreader.Spread("fs.changed", "s1", nil), nil)
	requireEqual(t, source.TakeSpread(), []domainevent.Spread{{Name: "fs.changed", Space: "s1", Folders: []string{"repo:/a", "repo:/b"}}})
}

func TestSpreadMapsAHostError(t *testing.T) {
	faults := domainfault.NewFaults()
	faults.Inject(domainfault.CallEventsSpread, domainfault.NewError(domainfault.KindFailed, "boom"), 1)
	err := event.NewSpreader(domainevent.Table(domainevent.NewEvents(faults))).Spread("fs.changed", "s1", []string{"repo:/a"})
	var failure problem.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindFailed)
}
