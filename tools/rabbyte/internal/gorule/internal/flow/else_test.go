package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/flow"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestElse(t *testing.T) {
	ruletest.RunFileCases(t, flow.Else, []ruletest.Case{
		ruletest.Body("plain else", "func f(a int) {\n\tif a > 0 {\n\t} else {\n\t}\n}\n", ruletest.At(3)),
		ruletest.Body("else if", "func f(a int) {\n\tif a > 0 {\n\t} else if a < 0 {\n\t}\n}\n", ruletest.At(3)),
		ruletest.Body("guard clause is fine", "func f(a int) {\n\tif a > 0 {\n\t\treturn\n\t}\n}\n"),
	})
}
