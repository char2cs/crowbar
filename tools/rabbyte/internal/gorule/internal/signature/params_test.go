package signature_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
)

func TestParams(t *testing.T) {
	ruletest.RunFileCases(t, signature.Params, []ruletest.Case{
		ruletest.Body("single param inline is fine", "func f(a int) {}\n"),
		ruletest.Body("two params inline", "func f(a int, b int) {}\n", ruletest.At(1)),
		ruletest.Body("grouped names inline", "func f(a, b int) {}\n", ruletest.At(1)),
		ruletest.Body("one per line is fine", "func f(\n\ta int,\n\tb int,\n) {}\n"),
		ruletest.Body("closing paren shares a line", "func f(\n\ta int,\n\tb int) {}\n", ruletest.At(1)),
		ruletest.Body("first param shares the paren line", "func f(a int,\n\tb int,\n) {}\n", ruletest.At(1)),
		ruletest.Body("results inline", "func f(a int) (int, error) { return 0, nil }\n", ruletest.At(1)),
		ruletest.Body("results one per line", "func f(a int) (\n\tx int,\n\ty error,\n) {\n\treturn 0, nil\n}\n"),
		ruletest.Body("single result is fine", "func f() error { return nil }\n"),
		ruletest.Body("func literal with two params", "var _ = func(a int, b int) {}\n", ruletest.At(1)),
		ruletest.Body("params open on the line closing a multi-line type parameter list", "func f[S interface {\n\tA()\n}](\n\ta int,\n\tb int,\n) {}\n"),
		ruletest.Body("method receiver is not a param", "func (r T) f(a int) {}\n"),
	})
}
