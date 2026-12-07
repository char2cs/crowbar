//go:build roundtrip

package roundtrip

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func TestOperationFinishAndDrop(t *testing.T) {
	host := requireScenario(t, "operations")
	assert.Equal(t, []bindings.OperationsOutcome{
		bindings.OperationsOutcomeSucceeded{Value: ptr("r")},
		bindings.OperationsOutcomeSucceeded{},
		bindings.OperationsOutcomeFailed{Value: "bad"},
	}, host.Operations.Finished())
	assert.Equal(t, 3, host.Operations.Drops())
}
