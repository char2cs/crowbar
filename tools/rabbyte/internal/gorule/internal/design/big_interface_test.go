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
		{Name: "embedded interface from another package of the module", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tThree()\n\tFour()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tOne()\n\tTwo()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "aliased import of another package", Files: map[string]string{
			"a.go": "package p\n\nimport o \"example.com/m/other\"\n\ntype A interface {\n\to.B\n\tThree()\n\tFour()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tOne()\n\tTwo()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "embedded interface of another package within the limit", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tThree()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tOne()\n\tTwo()\n}\n"},
		}},
		{Name: "interface embedded through two packages", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tThree()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\nimport \"example.com/m/deep\"\n\ntype B interface {\n\tdeep.C\n\tOne()\n}\n"},
			"example.com/m/deep":  {"c.go": "package deep\n\ntype C interface {\n\tTwo()\n\tFour()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "package outside the module is not counted", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/elsewhere\"\n\ntype A interface {\n\telsewhere.B\n\tThree()\n\tFour()\n}\n",
		}},
		ruletest.Body("struct", "type A struct{}\n"),
	})
}
