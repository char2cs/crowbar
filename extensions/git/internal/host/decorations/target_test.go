package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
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
			decorations := decoration.NewDecorate(tableOf(source))
			badge := []decorate.Decoration{{Badge: &decorate.Badge{Tone: decorate.ToneMuted}}}
			requireEqual(t, decorations.Set(tc.target, "row.badges", badge), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 1)
			requireEqual(t, decorations.Clear(tc.target, "row.badges"), nil)
			requireEqual(t, len(source.Get(tc.want, "row.badges")), 0)
		})
	}
}

func TestDecorateRejectsAnUnknownTargetKind(t *testing.T) {
	decorations := decoration.NewDecorate(tableOf(fake.NewDecorations(fake.NewFaults())))
	target := decorate.Target{Kind: "panel", ID: "p"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure guest.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, guest.KindInvalid)
	}
}
