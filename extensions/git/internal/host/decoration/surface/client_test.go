package surface_test

import (
	"errors"
	"reflect"
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(decorationfake.TableOf(domaindecoration.NewDecorations(faults)))
	target := domaintarget.Target{Kind: domaintarget.Folder, ID: "f"}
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
