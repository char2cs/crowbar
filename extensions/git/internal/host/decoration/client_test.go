package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(tableOf(fakedecoration.NewDecorations(faults)))
	target := target.Target{Kind: target.TargetFolder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure guest.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, guest.KindFailed)
	}
}
