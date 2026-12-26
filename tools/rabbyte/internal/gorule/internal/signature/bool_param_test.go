package signature_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func TestBoolParam(t *testing.T) {
	ruletest.RunFileCases(t, signature.BoolParam, []ruletest.Case{
		ruletest.Body("bool param", "func f(a bool) {}\n", ruletest.At(1)),
		ruletest.Body("grouped bool params", "func f(a, b bool) {}\n", ruletest.At(1), ruletest.At(1)),
		ruletest.Body("bool result is fine", "func f() bool { return true }\n"),
		ruletest.Body("func literal", "var _ = func(on bool) {}\n", ruletest.At(1)),
		ruletest.Body("variadic bool", "func f(a ...bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool slice", "func f(a []bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool array", "func f(a [2]bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool map value", "func f(a map[string]bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool map key", "func f(a map[bool]string) {}\n", ruletest.At(1)),
		ruletest.Body("func taking bool", "func f(a func(bool)) {}\n", ruletest.At(1)),
		ruletest.Body("func returning bool", "func f(a func() bool) {}\n"),
		ruletest.Body("pointer to bool", "func f(a *bool) {}\n", ruletest.At(1)),
		ruletest.Body("channel of bool", "func f(a chan bool) {}\n", ruletest.At(1)),
		ruletest.Body("receive channel of bool", "func f(a <-chan bool) {}\n", ruletest.At(1)),
		ruletest.Body("interface method param", "type A interface {\n\tRun(on bool)\n}\n", ruletest.At(2)),
		ruletest.Body("interface method result is fine", "type A interface {\n\tOn() bool\n}\n"),
		ruletest.Body("non bool params", "func f(a int, b string) {}\n"),
	})
}

func TestBoolParams(t *testing.T) {
	ruletest.RunPackageCases(t, func(pkg *source.Package) []finding.Finding {
		return signature.BoolParams([]*source.Package{pkg})
	}, []ruletest.Case{
		ruletest.Body("reported across a package", "func f(a bool) {}\n", ruletest.At(1)),
	})
}
