package state_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/state"
)

func TestInitFunc(t *testing.T) {
	ruletest.RunFileCases(t, state.InitFunc, []ruletest.Case{
		ruletest.Body("init function", "func init() {}\n", ruletest.At(1)),
		ruletest.Body("method named init is fine", "func (t T) init() {}\n"),
		ruletest.Body("no init", "func f() {}\n"),
	})
}
