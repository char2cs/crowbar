package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func runCycle(
	name string,
) func(context.Context, harness.Flow) error {
	for _, routine := range cycle.Mix() {
		if routine.Name == name {
			return routine.Run
		}
	}
	return nil
}

func TestCyclesListEveryFlowOfTheMix(t *testing.T) {
	names := make([]string, 0, len(cycle.Mix()))
	for _, routine := range cycle.Mix() {
		names = append(names, routine.Name)
	}

	assert.Equal(t, []string{"thread", "terminal", "tree", "git", "reconnect"}, names)
}
