package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestBigInterface(t *testing.T) {
	ruletest.RunPackageCases(t, design.BigInterface, []ruletest.Case{
		ruletest.Body("thirteen methods", "type A interface {\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n\tM4()\n\tM5()\n\tM6()\n\tM7()\n\tM8()\n\tM9()\n\tM10()\n\tM11()\n\tM12()\n}\n", ruletest.At(1)),
		ruletest.Body("twelve methods", "type A interface {\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n\tM4()\n\tM5()\n\tM6()\n\tM7()\n\tM8()\n\tM9()\n\tM10()\n\tM11()\n}\n"),
		ruletest.Body("imported embedded interfaces are not counted", "type A interface {\n\tfmt.Stringer\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n\tM4()\n\tM5()\n\tM6()\n\tM7()\n\tM8()\n\tM9()\n\tM10()\n\tM11()\n}\n"),
		ruletest.Body("local embedded interface is counted", "type B interface {\n\tB0()\n\tB1()\n\tB2()\n\tB3()\n\tB4()\n\tB5()\n\tB6()\n}\n\ntype A interface {\n\tB\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n}\n", ruletest.At(11)),
		ruletest.Body("embedded within limit", "type B interface {\n\tB1()\n}\n\ntype A interface {\n\tB\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n\tN6()\n\tN7()\n\tN8()\n\tN9()\n\tN10()\n}\n"),
		ruletest.Body("embedding cycle terminates", "type A interface {\n\tB\n\tOne()\n}\n\ntype B interface {\n\tA\n\tTwo()\n}\n"),
		{Name: "embedded interface from another file", Files: map[string]string{
			"a.go": "package p\n\ntype A interface {\n\tB\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n}\n",
			"b.go": "package p\n\ntype B interface {\n\tB0()\n\tB1()\n\tB2()\n\tB3()\n\tB4()\n\tB5()\n\tB6()\n}\n",
		}, Want: []string{"a.go:3"}},
		{Name: "embedded interface from another package of the module", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tB0()\n\tB1()\n\tB2()\n\tB3()\n\tB4()\n\tB5()\n\tB6()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "aliased import of another package", Files: map[string]string{
			"a.go": "package p\n\nimport o \"example.com/m/other\"\n\ntype A interface {\n\to.B\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tB0()\n\tB1()\n\tB2()\n\tB3()\n\tB4()\n\tB5()\n\tB6()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "embedded interface of another package within the limit", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\ntype B interface {\n\tB0()\n\tB1()\n\tB2()\n\tB3()\n\tB4()\n\tB5()\n\tB6()\n}\n"},
		}},
		{Name: "interface embedded through two packages", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/m/other\"\n\ntype A interface {\n\tother.B\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n}\n",
		}, Peers: map[string]map[string]string{
			"example.com/m/other": {"b.go": "package other\n\nimport \"example.com/m/deep\"\n\ntype B interface {\n\tdeep.C\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n}\n"},
			"example.com/m/deep":  {"c.go": "package deep\n\ntype C interface {\n\tC0()\n\tC1()\n\tC2()\n\tC3()\n\tC4()\n}\n"},
		}, Want: []string{"a.go:5"}},
		{Name: "package outside the module is not counted", Files: map[string]string{
			"a.go": "package p\n\nimport \"example.com/elsewhere\"\n\ntype A interface {\n\telsewhere.B\n\tN0()\n\tN1()\n\tN2()\n\tN3()\n\tN4()\n\tN5()\n\tN6()\n\tN7()\n\tN8()\n\tN9()\n\tN10()\n\tN11()\n\t}\n",
		}},
		ruletest.Body("struct", "type A struct{}\n"),
	})
}
