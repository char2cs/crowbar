package filescope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
)

func TestHunkAnchorsUseTheNumberingOfTheChosenSide(t *testing.T) {
	file := filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{OldStart: 100, OldLines: 2, NewStart: 5, NewLines: 2}}}
	tests := []struct {
		name  string
		start int
		side  string
		ok    bool
	}{
		{"new numbering on right", 5, "right", true},
		{"old numbering on right", 100, "right", false},
		{"old numbering on left", 100, "left", true},
		{"new numbering on left", 5, "left", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(file)
			_, err := built.call(invoke.NamePost, postArgsFor("a.go", tc.start, tc.start, tc.side, "b"))
			equal(t, tc.ok, err == nil)
		})
	}
}
