package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestBoolParam(t *testing.T) {
	RunFileCases(t, gorule.BoolParam, []Case{
		Body("bool param", "func f(a bool) {}\n", At(1)),
		Body("grouped bool params", "func f(a, b bool) {}\n", At(1), At(1)),
		Body("bool result is fine", "func f() bool { return true }\n"),
		Body("func literal", "var _ = func(on bool) {}\n", At(1)),
		Body("non bool params", "func f(a int, b string) {}\n"),
	})
}
