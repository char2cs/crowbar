package viewed_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
)

func TestMarksAreSetReplacedAndCleared(t *testing.T) {
	marks := viewed.New(newRecords().store())
	requireNoError(t, marks.Mark(owner, []change.ViewedMark{{Path: "a.go", Signature: "M||1|0"}, {Path: "dir/b.go", Signature: "A||2|0"}}))
	requireNoError(t, marks.Mark(owner, []change.ViewedMark{{Path: "a.go", Signature: "M||5|0"}}))
	requireNoError(t, marks.Clear(owner, []string{"dir/b.go", "never-marked"}))
	held, pages := everyMark(t, marks)
	requireEqual(t, held, map[string]string{"a.go": "M||5|0"})
	requireEqual(t, pages, 1)
}
