//go:build roundtrip

package work_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	"github.com/stretchr/testify/assert"

	rtoperations "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/operations"
)

func TestOperationFinishAndDrop(t *testing.T) {
	host := harness.Require(t, "operations")
	assert.Equal(t, []rtoperations.Outcome{
		rtoperations.OutcomeSucceeded{Value: verify.Ptr("r")},
		rtoperations.OutcomeSucceeded{},
		rtoperations.OutcomeFailed{Value: "bad"},
	}, host.Operations.Finished())
	assert.Equal(t, 3, host.Operations.Drops())
}
