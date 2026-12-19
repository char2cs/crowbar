package surface_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFailed, "boom"), 1)
	faults.Inject(fake.CallDecorationsClear, fake.NewError(fake.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(decorationfake.TableOf(fake.NewDecorations(faults)))
	target := decorate.Target{Kind: decorate.TargetFolder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, problem.KindFailed)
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
