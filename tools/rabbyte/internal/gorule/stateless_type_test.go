package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestStatelessType(t *testing.T) {
	RunPackageCases(t, gorule.StatelessType, []Case{
		Body("empty struct with method", "type A struct{}\n\nfunc (A) Do() {}\n", At(1)),
		Body("pointer receiver", "type A struct{}\n\nfunc (a *A) Do() {}\n", At(1)),
		Body("empty struct without methods", "type A struct{}\n"),
		Body("struct with fields", "type A struct{ n int }\n\nfunc (a A) Do() {}\n"),
		Body("non struct type", "type A int\n\nfunc (a A) Do() {}\n"),
		{Name: "test files are skipped", Files: map[string]string{"a_test.go": header + "type fake struct{}\n\nfunc (fake) Do() {}\n"}},
		{Name: "method in sibling file", Files: map[string]string{
			"a.go":      header + "type A struct{}\n",
			"a_func.go": header + "func (A) Do() {}\n",
		}, Want: []string{"a.go:3"}},
	})
}
