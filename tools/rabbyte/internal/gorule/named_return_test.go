package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestNamedReturn(t *testing.T) {
	RunFileCases(t, gorule.NamedReturn, []Case{
		Body("var local returned", "func f() int {\n\tvar x int\n\tx = 1\n\treturn x\n}\n", At(4)),
		Body("zero literal returned", "func f() []int {\n\tx := []int{}\n\treturn x\n}\n", At(3)),
		Body("make returned", "func f() map[string]int {\n\tx := make(map[string]int)\n\treturn x\n}\n", At(3)),
		Body("address of literal returned", "func f() *T {\n\tx := &T{}\n\treturn x\n}\n", At(3)),
		Body("call result returned is fine", "func f() int {\n\tx := g()\n\treturn x\n}\n"),
		Body("named results are fine", "func f() (x int) {\n\tx = 1\n\treturn x\n}\n"),
		Body("naked return", "func f() (x int) {\n\tx = 1\n\treturn\n}\n", At(3)),
		Body("bare return without results is fine", "func f() {\n\treturn\n}\n"),
		Body("literal inside named function is its own scope", "func f() (x int) {\n\tg(func() {\n\t\treturn\n\t})\n\treturn 1\n}\n"),
		Body("function without body", "func f() int\n"),
		Body("var with value is fine", "func f() int {\n\tvar x int = g()\n\treturn x\n}\n"),
	})
}
