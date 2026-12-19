package surface_test

import (
	"errors"
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(rootfix.TableOf(domaindecoration.NewDecorations(faults)))
	target := domaintarget.Target{Kind: domaintarget.Folder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		rootfix.RequireEqual(t, errors.As(err, &failure), true)
		rootfix.RequireEqual(t, failure.Kind, problem.KindFailed)
	}
}
