package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestBigInterface(t *testing.T) {
	RunFileCases(t, gorule.BigInterface, []Case{
		Body("four methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n\tFour()\n}\n", At(1)),
		Body("three methods", "type A interface {\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		Body("embedded interfaces are not counted", "type A interface {\n\tfmt.Stringer\n\tOne()\n\tTwo()\n\tThree()\n}\n"),
		Body("struct", "type A struct{}\n"),
	})
}
