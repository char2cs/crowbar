package option_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateSetAddressesEveryTargetKind(t *testing.T) {
	cases := []struct {
		name   string
		target decorate.Target
		want   fake.Target
	}{
		{"folder", decorate.Target{Kind: "folder", ID: "f"}, fake.Target{Kind: fake.TargetFolder, ID: "f"}},
		{"thread", decorate.Target{Kind: "thread", ID: "t"}, fake.Target{Kind: fake.TargetThread, ID: "t"}},
		{"space", decorate.Target{Kind: "space", ID: "s"}, fake.Target{Kind: fake.TargetSpace, ID: "s"}},
		{"file", decorate.Target{Kind: "file", ID: "s", Path: "a/b.go"}, fake.Target{Kind: fake.TargetFile, ID: "s", Path: "a/b.go"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := fake.NewDecorations(fake.NewFaults())
			decorations := decoration.NewDecorate(decorationfake.TableOf(source))
			badge := []decorate.Decoration{{Badge: &decorate.Badge{Tone: decorate.ToneMuted}}}
			requireEqual(t, decorations.Set(tc.target, "row.badges", badge), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 1)
			requireEqual(t, decorations.Clear(tc.target, "row.badges"), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 0)
		})
	}
}

func TestDecorateRejectsAnUnknownTargetKind(t *testing.T) {
	decorations := decoration.NewDecorate(decorationfake.TableOf(fake.NewDecorations(fake.NewFaults())))
	target := decorate.Target{Kind: "panel", ID: "p"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, problem.KindInvalid)
	}
}
