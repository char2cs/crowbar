package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestBigInterface(t *testing.T) {
	RunPackageCases(t, gorule.BigInterface, []Case{
		Body("four methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n\tFour()\n}\n", At(1)),
		Body("three methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		Body("imported embedded interfaces are not counted", "type A interface {\n\tfmt.Stringer\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		Body("local embedded interface is counted", "type B interface {\n\tOne()\n\tTwo()\n}\n\ntype A interface {\n\tB\n\tThree()\n\tFour()\n}\n", At(6)),
		Body("embedded within limit", "type B interface {\n\tOne()\n}\n\ntype A interface {\n\tB\n\tTwo()\n}\n"),
		Body("embedding cycle terminates", "type A interface {\n\tB\n\tOne()\n}\n\ntype B interface {\n\tA\n\tTwo()\n}\n"),
		{Name: "embedded interface from another file", Files: map[string]string{
			"a.go": "package p\n\ntype A interface {\n\tB\n\tThree()\n\tFour()\n}\n",
			"b.go": "package p\n\ntype B interface {\n\tOne()\n\tTwo()\n}\n",
		}, Want: []string{"a.go:3"}},
		Body("struct", "type A struct{}\n"),
	})
}
