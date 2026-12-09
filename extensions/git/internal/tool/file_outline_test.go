package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestOutlineMatchesFilesByEitherNameAndHunkBounds(t *testing.T) {
	file := tool.FileOutline{
		Path: "new.go", OldPath: "old.go",
		Hunks: []tool.Hunk{{NewStart: 10, NewLines: 3}, {NewStart: 20, NewLines: 1}},
	}
	tests := []struct {
		name  string
		path  string
		start int
		end   int
		ok    bool
	}{
		{"first line", "new.go", 10, 10, true},
		{"last line", "new.go", 12, 12, true},
		{"past last line", "new.go", 12, 13, false},
		{"before first line", "new.go", 9, 10, false},
		{"second hunk", "new.go", 20, 20, true},
		{"between hunks", "new.go", 13, 19, false},
		{"old path", "old.go", 11, 12, true},
		{"other file", "other.go", 11, 12, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(file)
			_, err := built.call(tool.NamePost, postArgsFor(tc.path, tc.start, tc.end, "right", "b"))
			equal(t, tc.ok, err == nil)
		})
	}
}
