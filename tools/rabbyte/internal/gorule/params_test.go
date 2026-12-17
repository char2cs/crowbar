package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestParams(t *testing.T) {
	RunFileCases(t, gorule.Params, []Case{
		Body("single param inline is fine", "func f(a int) {}\n"),
		Body("two params inline", "func f(a int, b int) {}\n", At(1)),
		Body("grouped names inline", "func f(a, b int) {}\n", At(1)),
		Body("one per line is fine", "func f(\n\ta int,\n\tb int,\n) {}\n"),
		Body("closing paren shares a line", "func f(\n\ta int,\n\tb int) {}\n", At(1)),
		Body("first param shares the paren line", "func f(a int,\n\tb int,\n) {}\n", At(1)),
		Body("results inline", "func f(a int) (int, error) { return 0, nil }\n", At(1)),
		Body("results one per line", "func f(a int) (\n\tx int,\n\ty error,\n) {\n\treturn 0, nil\n}\n"),
		Body("single result is fine", "func f() error { return nil }\n"),
		Body("func literal with two params", "var _ = func(a int, b int) {}\n", At(1)),
		Body("params open on the line closing a multi-line type parameter list", "func f[S interface {\n\tA()\n}](\n\ta int,\n\tb int,\n) {}\n"),
		Body("method receiver is not a param", "func (r T) f(a int) {}\n"),
	})
}
