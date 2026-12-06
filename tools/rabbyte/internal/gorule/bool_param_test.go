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
		Body("variadic bool", "func f(a ...bool) {}\n", At(1)),
		Body("bool slice", "func f(a []bool) {}\n", At(1)),
		Body("bool array", "func f(a [2]bool) {}\n", At(1)),
		Body("bool map value", "func f(a map[string]bool) {}\n", At(1)),
		Body("bool map key", "func f(a map[bool]string) {}\n", At(1)),
		Body("func taking bool", "func f(a func(bool)) {}\n", At(1)),
		Body("func returning bool", "func f(a func() bool) {}\n"),
		Body("pointer to bool", "func f(a *bool) {}\n", At(1)),
		Body("channel of bool", "func f(a chan bool) {}\n", At(1)),
		Body("receive channel of bool", "func f(a <-chan bool) {}\n", At(1)),
		Body("interface method param", "type A interface {\n\tRun(on bool)\n}\n", At(2)),
		Body("interface method result is fine", "type A interface {\n\tOn() bool\n}\n"),
		Body("non bool params", "func f(a int, b string) {}\n"),
	})
}
