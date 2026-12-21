package place_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs/internal/place"
)

func TestWithin(t *testing.T) {
	tests := []struct {
		name       string
		root       string
		path       string
		wantRel    string
		wantInside bool
	}{
		{name: "the root itself", root: "/r", path: "/r", wantRel: ".", wantInside: true},
		{name: "a child", root: "/r", path: "/r/a/b", wantRel: "a/b", wantInside: true},
		{name: "a sibling", root: "/r", path: "/x", wantRel: "../x"},
		{name: "the parent", root: "/r/a", path: "/r", wantRel: ".."},
		{name: "mixed absolute and relative", root: "/r", path: "r", wantRel: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rel, inside := place.Within(tt.root, tt.path)

			require.Equal(t, tt.wantRel, rel)
			require.Equal(t, tt.wantInside, inside)
		})
	}
}

func TestMatch(t *testing.T) {
	tests := []struct {
		name        string
		spelled     string
		canonical   string
		clean       string
		wantRel     string
		wantMatched bool
	}{
		{name: "canonical root", spelled: "/link", canonical: "/real", clean: "/real/a", wantRel: "a", wantMatched: true},
		{name: "spelled root", spelled: "/link", canonical: "/real", clean: "/link/a", wantRel: "a", wantMatched: true},
		{name: "neither", spelled: "/link", canonical: "/real", clean: "/other", wantRel: "../other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matched, rel := place.Match(tt.spelled, tt.canonical, tt.clean)

			require.Equal(t, tt.wantMatched, matched)
			require.Equal(t, tt.wantRel, rel)
		})
	}
}
