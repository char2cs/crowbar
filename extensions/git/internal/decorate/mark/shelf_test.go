package mark_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
)

func TestABoardHoldsNoMoreThanItsRoom(t *testing.T) {
	board := mark.NewBoard(100)
	for at := range 100000 {
		board.Add(mark.Entry{Path: fmt.Sprintf("group-%03d/file-%06d", at%1000, at), Kind: mark.KindModified})
	}
	if marks := board.Marks(); len(marks) != 100 || marks[0].Path != "group-000" {
		t.Fatalf("%d marks, first %+v", len(marks), marks[0])
	}
}
