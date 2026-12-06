package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestElse(t *testing.T) {
	RunFileCases(t, gorule.Else, []Case{
		Body("plain else", "func f(a int) {\n\tif a > 0 {\n\t} else {\n\t}\n}\n", At(3)),
		Body("else if", "func f(a int) {\n\tif a > 0 {\n\t} else if a < 0 {\n\t}\n}\n", At(3)),
		Body("guard clause is fine", "func f(a int) {\n\tif a > 0 {\n\t\treturn\n\t}\n}\n"),
	})
}
