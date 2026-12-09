package forge_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestTileLabel(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"lowercase letter", "crowbar", "C"},
		{"skips punctuation", "-.rabbyte", "R"},
		{"digit", "9lives", "9"},
		{"unicode letter", "élan", "É"},
		{"nothing usable", "--", "?"},
		{"empty", "", "?"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, forge.TileOf(tc.in).Label, tc.want)
		})
	}
}

func TestTileColor(t *testing.T) {
	palette := []string{
		"avatar-rose", "avatar-amber", "avatar-emerald", "avatar-cyan",
		"avatar-indigo", "avatar-violet", "avatar-slate", "avatar-pink",
	}
	requireEqual(t, forge.TileOf("").Color, "avatar-violet")
	names := []string{"crowbar", "rabbyte", "app", "api", "docs", "web", "core", "tools", "x"}
	seen := map[string]bool{}
	for _, name := range names {
		color := forge.TileOf(name).Color
		requireEqual(t, slices.Contains(palette, color), true)
		requireEqual(t, forge.TileOf(name).Color, color)
		seen[color] = true
	}
	requireEqual(t, len(seen) > 1, true)
}
