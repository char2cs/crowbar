package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/flow"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestCondition(t *testing.T) {
	ruletest.RunFileCases(t, flow.Condition, []ruletest.Case{
		ruletest.Body("two operands is fine", "func f() {\n\tif a && b {\n\t}\n}\n"),
		ruletest.Body("three operands", "func f() {\n\tif a && b || c {\n\t}\n}\n", ruletest.At(2)),
		ruletest.Body("parenthesized group counts", "func f() {\n\tif (a || b) && c {\n\t}\n}\n", ruletest.At(2)),
		ruletest.Body("for condition", "func f() {\n\tfor a && b && c {\n\t}\n}\n", ruletest.At(2)),
		ruletest.Body("comparisons are single operands", "func f() {\n\tif a == b && c != d {\n\t}\n}\n"),
		ruletest.Body("infinite for has no condition", "func f() {\n\tfor {\n\t}\n}\n"),
	})
}
