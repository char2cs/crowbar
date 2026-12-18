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
	for _, cycle := range cycle.Mix() {
		if cycle.Name == name {
			return cycle.Run
		}
	}
	return nil
}

func TestCyclesListEveryFlowOfTheMix(t *testing.T) {
	names := make([]string, 0, len(cycle.Mix()))
	for _, cycle := range cycle.Mix() {
		names = append(names, cycle.Name)
	}

	assert.Equal(t, []string{"thread", "terminal", "tree", "git", "reconnect"}, names)
}
