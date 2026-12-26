package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestStatelessType(t *testing.T) {
	ruletest.RunPackageCases(t, design.StatelessType, []ruletest.Case{
		ruletest.Body("empty struct with method", "type A struct{}\n\nfunc (A) Do() {}\n", ruletest.At(1)),
		ruletest.Body("pointer receiver", "type A struct{}\n\nfunc (a *A) Do() {}\n", ruletest.At(1)),
		ruletest.Body("empty struct without methods", "type A struct{}\n"),
		ruletest.Body("struct with fields", "type A struct{ n int }\n\nfunc (a A) Do() {}\n"),
		ruletest.Body("non struct type", "type A int\n\nfunc (a A) Do() {}\n"),
		{Name: "tests tree is skipped", Files: map[string]string{"api/tests/a.go": ruletest.Header + "type fake struct{}\n\nfunc (fake) Do() {}\n"}},
		{Name: "test files are skipped", Files: map[string]string{"a_test.go": ruletest.Header + "type fake struct{}\n\nfunc (fake) Do() {}\n"}},
		{Name: "method in sibling file", Files: map[string]string{
			"a.go":      ruletest.Header + "type A struct{}\n",
			"a_func.go": ruletest.Header + "func (A) Do() {}\n",
		}, Want: []string{"a.go:3"}},
	})
}
