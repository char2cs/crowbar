package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestInitFunc(t *testing.T) {
	RunFileCases(t, gorule.InitFunc, []Case{
		Body("init function", "func init() {}\n", At(1)),
		Body("method named init is fine", "func (t T) init() {}\n"),
		Body("no init", "func f() {}\n"),
	})
}
