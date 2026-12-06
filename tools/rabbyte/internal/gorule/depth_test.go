package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestDepth(t *testing.T) {
	RunFileCases(t, gorule.Depth, []Case{
		Body("two levels is fine", "func f() {\n\tfor {\n\t\tif true {\n\t\t}\n\t}\n}\n"),
		Body("third level is flagged", "func f() {\n\tfor {\n\t\tif true {\n\t\t\tswitch {\n\t\t\t}\n\t\t}\n\t}\n}\n", At(4)),
		Body("func literal counts as a level", "func f() {\n\tg(func() {\n\t\tif true {\n\t\t\tfor {\n\t\t\t}\n\t\t}\n\t})\n}\n", At(4)),
		Body("else if does not add depth", "func f(a int) {\n\tif a == 1 {\n\t} else if a == 2 {\n\t\tif a == 3 {\n\t\t}\n\t}\n}\n"),
		Body("select and range count", "func f() {\n\tfor range c {\n\t\tselect {\n\t\tcase <-d:\n\t\t\tfor {\n\t\t\t}\n\t\t}\n\t}\n}\n", At(5)),
		Body("type switch counts", "func f() {\n\tif a {\n\t\tif b {\n\t\t\tswitch x.(type) {\n\t\t\t}\n\t\t}\n\t}\n}\n", At(4)),
		Body("flat body is fine", "func f() {\n\ta()\n\tb()\n}\n"),
	})
}
