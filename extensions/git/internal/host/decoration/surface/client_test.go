package surface_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFailed, "boom"), 1)
	faults.Inject(fake.CallDecorationsClear, fake.NewError(fake.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(rootfix.TableOf(fake.NewDecorations(faults)))
	target := decorate.Target{Kind: decorate.TargetFolder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		rootfix.RequireEqual(t, errors.As(err, &failure), true)
		rootfix.RequireEqual(t, failure.Kind, problem.KindFailed)
	}
}
