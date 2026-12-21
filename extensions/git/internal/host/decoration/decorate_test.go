package decoration_test

import (
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestNewDecorateClearsASurface(t *testing.T) {
	decorations := decoration.NewDecorate(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, decorations.Clear(domaintarget.Target{Kind: domaintarget.Thread, ID: "t1"}, "s"), nil)
}
