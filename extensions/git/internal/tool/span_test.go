package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestRangesNearestTheAnchorAreListedFirst(t *testing.T) {
	hunks := make([]tool.Hunk, 0, 10)
	for index := range 10 {
		hunks = append(hunks, tool.Hunk{NewStart: 10*index + 1, NewLines: 2})
	}
	tests := []struct {
		name  string
		start int
		end   int
		want  string
	}{
		{"anchor before every range", 3, 3, "are: 1-2, 11-12, "},
		{"anchor between ranges", 45, 46, "are: 1-2, 11-12, 21-22, 31-32, 41-42, 51-52, 61-62, 71-72 (2"},
		{"anchor after every range", 200, 201, "are: 21-22, 31-32, 41-42, 51-52, 61-62, 71-72, 81-82, 91-92 (2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(tool.FileOutline{Path: "a.go", Hunks: hunks})
			args := postArgsFor("a.go", tc.start, tc.end, "right", "b")
			contains(t, built.failure(t, tool.NamePost, args).Message, tc.want)
		})
	}
}
