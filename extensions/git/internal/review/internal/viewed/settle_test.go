package viewed_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
)

func TestMarksKeptInOneRecordAreTakenOver(t *testing.T) {
	records := newRecords()
	marks := viewed.New(records.store())
	requireNoError(t, marks.Mark(owner, []change.ViewedMark{{Path: "a.go", Signature: "new"}}))
	_, err := records.host.Set("review/o1/viewed", []byte(`{"a.go":"old","dir/b.go":"M||2|0"}`), nil)
	requireNoError(t, err)

	requireNoError(t, marks.Clear(owner, []string{"c.go"}))

	held, _ := everyMark(t, marks)
	requireEqual(t, held, map[string]string{"a.go": "new", "dir/b.go": "M||2|0"})
	_, found, err := records.host.Get("review/o1/viewed")
	requireNoError(t, err)
	requireEqual(t, found, false)
}
