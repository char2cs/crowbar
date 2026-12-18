//go:build roundtrip

package roundtrip

import (
	"testing"

	"github.com/stretchr/testify/assert"

	rtoperations "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/operations"
)

func TestOperationFinishAndDrop(t *testing.T) {
	host := requireScenario(t, "operations")
	assert.Equal(t, []rtoperations.Outcome{
		rtoperations.OutcomeSucceeded{Value: ptr("r")},
		rtoperations.OutcomeSucceeded{},
		rtoperations.OutcomeFailed{Value: "bad"},
	}, host.Operations.Finished())
	assert.Equal(t, 3, host.Operations.Drops())
}
