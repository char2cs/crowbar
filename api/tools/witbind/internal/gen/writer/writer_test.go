package writer

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
)

func TestWriter(t *testing.T) {
	var w Writer
	w.Emitf("a%d", 1)
	w.Raw("b")
	w.Function("func f%[1]s(v %[2]s, a *%[3]sCtx) {\n", &collect.Entry{Key: "K", Go: "T"}, "body\n")
	want := "a1bfunc fK(v T, a *abi.Ctx) {\nbody\n}\n\n"
	if w.String() != want {
		t.Fatalf("String() = %q, want %q", w.String(), want)
	}
}

func TestNewLocalDropsQualifier(t *testing.T) {
	w := NewLocal()
	w.Function(SigLiftFlat, &collect.Entry{Key: "K", Go: "T"}, "")
	want := "func LiftFlatK(a *Ctx, in *In) (v T, err error) {\n}\n\n"
	if w.String() != want {
		t.Fatalf("String() = %q, want %q", w.String(), want)
	}
}
