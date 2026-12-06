package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestCondition(t *testing.T) {
	RunFileCases(t, gorule.Condition, []Case{
		Body("two operands is fine", "func f() {\n\tif a && b {\n\t}\n}\n"),
		Body("three operands", "func f() {\n\tif a && b || c {\n\t}\n}\n", At(2)),
		Body("parenthesized group counts", "func f() {\n\tif (a || b) && c {\n\t}\n}\n", At(2)),
		Body("for condition", "func f() {\n\tfor a && b && c {\n\t}\n}\n", At(2)),
		Body("comparisons are single operands", "func f() {\n\tif a == b && c != d {\n\t}\n}\n"),
		Body("infinite for has no condition", "func f() {\n\tfor {\n\t}\n}\n"),
	})
}
