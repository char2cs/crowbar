package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/flow"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestDepth(t *testing.T) {
	ruletest.RunFileCases(t, flow.Depth, []ruletest.Case{
		ruletest.Body("two levels is fine", "func f() {\n\tfor {\n\t\tif true {\n\t\t}\n\t}\n}\n"),
		ruletest.Body("third level is flagged", "func f() {\n\tfor {\n\t\tif true {\n\t\t\tswitch {\n\t\t\t}\n\t\t}\n\t}\n}\n", ruletest.At(4)),
		ruletest.Body("func literal counts as a level", "func f() {\n\tg(func() {\n\t\tif true {\n\t\t\tfor {\n\t\t\t}\n\t\t}\n\t})\n}\n", ruletest.At(4)),
		ruletest.Body("else if does not add depth", "func f(a int) {\n\tif a == 1 {\n\t} else if a == 2 {\n\t\tif a == 3 {\n\t\t}\n\t}\n}\n"),
		ruletest.Body("select and range count", "func f() {\n\tfor range c {\n\t\tselect {\n\t\tcase <-d:\n\t\t\tfor {\n\t\t\t}\n\t\t}\n\t}\n}\n", ruletest.At(5)),
		ruletest.Body("type switch counts", "func f() {\n\tif a {\n\t\tif b {\n\t\t\tswitch x.(type) {\n\t\t\t}\n\t\t}\n\t}\n}\n", ruletest.At(4)),
		ruletest.Body("flat body is fine", "func f() {\n\ta()\n\tb()\n}\n"),
	})
}
