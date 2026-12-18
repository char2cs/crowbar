package writer

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
)

func TestWriter(t *testing.T) {
	var w Writer
	w.Emitf("a%d", 1)
	w.Raw("b")
	w.Function("func f%s(v %s) {\n", &collect.Entry{Key: "K", Go: "T"}, "body\n")
	want := "a1bfunc fK(v T) {\nbody\n}\n\n"
	if w.String() != want {
		t.Fatalf("String() = %q, want %q", w.String(), want)
	}
}
