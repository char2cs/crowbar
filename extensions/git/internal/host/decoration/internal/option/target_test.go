package option_test

import (
	"errors"
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainviewx "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateSetAddressesEveryTargetKind(t *testing.T) {
	cases := []struct {
		name   string
		target domaintarget.Target
		want   domainview.Target
	}{
		{"folder", domaintarget.Target{Kind: "folder", ID: "f"}, domainview.Target{Kind: domainview.TargetFolder, ID: "f"}},
		{"thread", domaintarget.Target{Kind: "thread", ID: "t"}, domainview.Target{Kind: domainview.TargetThread, ID: "t"}},
		{"space", domaintarget.Target{Kind: "space", ID: "s"}, domainview.Target{Kind: domainview.TargetSpace, ID: "s"}},
		{"file", domaintarget.Target{Kind: "file", ID: "s", Path: "a/b.go"}, domainview.Target{Kind: domainview.TargetFile, ID: "s", Path: "a/b.go"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := domaindecoration.NewDecorations(fault.NewFaults())
			decorations := decoration.NewDecorate(decorationfake.TableOf(source))
			badge := []domainviewx.Decoration{{Badge: &domainviewx.Badge{Tone: domainviewx.ToneMuted}}}
			requireEqual(t, decorations.Set(tc.target, "row.badges", badge), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 1)
			requireEqual(t, decorations.Clear(tc.target, "row.badges"), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 0)
		})
	}
}

func TestDecorateRejectsAnUnknownTargetKind(t *testing.T) {
	decorations := decoration.NewDecorate(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	target := domaintarget.Target{Kind: "panel", ID: "p"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, problem.KindInvalid)
	}
}
