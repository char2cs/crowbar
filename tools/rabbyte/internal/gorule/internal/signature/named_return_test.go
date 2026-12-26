package signature_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
)

func TestNamedReturn(t *testing.T) {
	ruletest.RunFileCases(t, signature.NamedReturn, []ruletest.Case{
		ruletest.Body("var local returned", "func f() int {\n\tvar x int\n\tx = 1\n\treturn x\n}\n", ruletest.At(4)),
		ruletest.Body("zero literal returned", "func f() []int {\n\tx := []int{}\n\treturn x\n}\n", ruletest.At(3)),
		ruletest.Body("make returned", "func f() map[string]int {\n\tx := make(map[string]int)\n\treturn x\n}\n", ruletest.At(3)),
		ruletest.Body("address of literal returned", "func f() *T {\n\tx := &T{}\n\treturn x\n}\n", ruletest.At(3)),
		ruletest.Body("call result returned is fine", "func f() int {\n\tx := g()\n\treturn x\n}\n"),
		ruletest.Body("named results are fine", "func f() (x int) {\n\tx = 1\n\treturn x\n}\n"),
		ruletest.Body("naked return", "func f() (x int) {\n\tx = 1\n\treturn\n}\n", ruletest.At(3)),
		ruletest.Body("bare return without results is fine", "func f() {\n\treturn\n}\n"),
		ruletest.Body("literal inside named function is its own scope", "func f() (x int) {\n\tg(func() {\n\t\treturn\n\t})\n\treturn 1\n}\n"),
		ruletest.Body("function without body", "func f() int\n"),
		ruletest.Body("var with value is fine", "func f() int {\n\tvar x int = g()\n\treturn x\n}\n"),
	})
}
