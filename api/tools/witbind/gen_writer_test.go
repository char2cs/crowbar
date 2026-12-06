package witbind

import "testing"

func TestGenWriter(t *testing.T) {
	var w genWriter
	w.emitf("a%d", 1)
	w.raw("b")
	w.function("func f%s(v %s) {\n", &genEntry{Key: "K", Go: "T"}, "body\n")
	want := "a1bfunc fK(v T) {\nbody\n}\n\n"
	if w.String() != want {
		t.Fatalf("String() = %q, want %q", w.String(), want)
	}
}
