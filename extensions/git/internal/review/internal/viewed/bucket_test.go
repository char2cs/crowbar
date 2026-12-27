package viewed_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
)

func TestMarksAreSpreadOverSixtyFourRecords(t *testing.T) {
	records := newRecords()
	var sent []change.ViewedMark
	for at := range 1000 {
		sent = append(sent, change.ViewedMark{Path: fmt.Sprint(at), Signature: "1"})
	}
	requireNoError(t, viewed.New(records.store()).Mark(owner, sent))
	keys, err := records.host.List("review/o1/viewed/")
	requireNoError(t, err)
	requireEqual(t, len(keys), 64)
}
