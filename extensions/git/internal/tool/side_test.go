package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestRejectionPointsAtTheOtherSide(t *testing.T) {
	tests := []struct {
		name string
		file tool.FileOutline
		side string
		want string
	}{
		{"right asked, left changed", tool.FileOutline{Path: "a.go", Hunks: []tool.Hunk{{OldStart: 2, OldLines: 1}}}, "right", `Re-anchor with side="left".`},
		{"left asked, right changed", tool.FileOutline{Path: "a.go", Hunks: []tool.Hunk{{NewStart: 2, NewLines: 1}}}, "left", `Re-anchor with side="right".`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(tc.file)
			contains(t, built.failure(t, tool.NamePost, postArgsFor("a.go", 1, 1, tc.side, "b")).Message, tc.want)
		})
	}
}
