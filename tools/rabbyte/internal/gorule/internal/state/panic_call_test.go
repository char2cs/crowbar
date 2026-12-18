package state_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/state"
)

func TestPanicCall(t *testing.T) {
	ruletest.RunFileCases(t, state.PanicCall, []ruletest.Case{
		ruletest.Body("panic in a library", "func f() {\n\tpanic(\"x\")\n}\n", ruletest.At(2)),
		{Name: "panic in main", Files: map[string]string{"a.go": "package main\n\nfunc f() {\n\tpanic(1)\n}\n"}},
		ruletest.Body("method named panic is fine", "func f() {\n\tx.panic()\n}\n"),
		ruletest.Body("no panic", "func f() {}\n"),
	})
}
