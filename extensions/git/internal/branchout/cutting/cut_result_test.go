package cutting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
)

func TestNoteResultEncodesTheNote(t *testing.T) {
	got, err := cutting.NoteResult("done")
	if err != nil || got.Value != `{"note":"done"}` {
		t.Fatalf("NoteResult = %+v, %v", got, err)
	}
}
