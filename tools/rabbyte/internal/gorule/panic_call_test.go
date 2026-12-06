package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestPanicCall(t *testing.T) {
	RunFileCases(t, gorule.PanicCall, []Case{
		Body("panic in a library", "func f() {\n\tpanic(\"x\")\n}\n", At(2)),
		{Name: "panic in main", Files: map[string]string{"a.go": "package main\n\nfunc f() {\n\tpanic(1)\n}\n"}},
		Body("method named panic is fine", "func f() {\n\tx.panic()\n}\n"),
		Body("no panic", "func f() {}\n"),
	})
}
