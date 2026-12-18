package combinefix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
)

func RequireFinished(
	t *testing.T,
	w *rootfix.World,
	note string,
) {
	if w.Operation.Failed {
		t.Fatalf("operation failed: %+v", w.Operation)
	}
	if !w.Operation.Succeeded {
		t.Fatalf("operation did not succeed: %+v", w.Operation)
	}
	if w.Operation.Note != note {
		t.Fatalf("note = %q, want %q", w.Operation.Note, note)
	}
}
