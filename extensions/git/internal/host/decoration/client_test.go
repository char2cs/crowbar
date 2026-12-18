package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFailed, "boom"), 1)
	faults.Inject(fake.CallDecorationsClear, fake.NewError(fake.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(tableOf(fake.NewDecorations(faults)))
	target := target.Target{Kind: target.TargetFolder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure guest.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, guest.KindFailed)
	}
}
