package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestBigInterface(t *testing.T) {
	ruletest.RunPackageCases(t, design.BigInterface, []ruletest.Case{
		ruletest.Body("four methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n\tFour()\n}\n", ruletest.At(1)),
		ruletest.Body("three methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		ruletest.Body("imported embedded interfaces are not counted", "type A interface {\n\tfmt.Stringer\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		ruletest.Body("local embedded interface is counted", "type B interface {\n\tOne()\n\tTwo()\n}\n\ntype A interface {\n\tB\n\tThree()\n\tFour()\n}\n", ruletest.At(6)),
		ruletest.Body("embedded within limit", "type B interface {\n\tOne()\n}\n\ntype A interface {\n\tB\n\tTwo()\n}\n"),
		ruletest.Body("embedding cycle terminates", "type A interface {\n\tB\n\tOne()\n}\n\ntype B interface {\n\tA\n\tTwo()\n}\n"),
		{Name: "embedded interface from another file", Files: map[string]string{
			"a.go": "package p\n\ntype A interface {\n\tB\n\tThree()\n\tFour()\n}\n",
			"b.go": "package p\n\ntype B interface {\n\tOne()\n\tTwo()\n}\n",
		}, Want: []string{"a.go:3"}},
		ruletest.Body("struct", "type A struct{}\n"),
	})
}
