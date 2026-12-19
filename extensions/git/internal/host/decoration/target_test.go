package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeview "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateSetAddressesEveryTargetKind(t *testing.T) {
	cases := []struct {
		name   string
		target target.Target
		want   fakeview.Target
	}{
		{"folder", target.Target{Kind: "folder", ID: "f"}, fakeview.Target{Kind: fakeview.TargetFolder, ID: "f"}},
		{"thread", target.Target{Kind: "thread", ID: "t"}, fakeview.Target{Kind: fakeview.TargetThread, ID: "t"}},
		{"space", target.Target{Kind: "space", ID: "s"}, fakeview.Target{Kind: fakeview.TargetSpace, ID: "s"}},
		{"file", target.Target{Kind: "file", ID: "s", Path: "a/b.go"}, fakeview.Target{Kind: fakeview.TargetFile, ID: "s", Path: "a/b.go"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := fakedecoration.NewDecorations(fault.NewFaults())
			decorations := decoration.NewDecorate(tableOf(source))
			badge := []view.Decoration{{Badge: &view.Badge{Tone: view.ToneMuted}}}
			requireEqual(t, decorations.Set(tc.target, "row.badges", badge), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 1)
			requireEqual(t, decorations.Clear(tc.target, "row.badges"), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 0)
		})
	}
}

func TestDecorateRejectsAnUnknownTargetKind(t *testing.T) {
	decorations := decoration.NewDecorate(tableOf(fakedecoration.NewDecorations(fault.NewFaults())))
	target := target.Target{Kind: "panel", ID: "p"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure guest.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, guest.KindInvalid)
	}
}
