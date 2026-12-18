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
	for _, cycle := range cycle.Cycles() {
		if cycle.Name == name {
			return cycle.Run
		}
	}
	return nil
}

func TestCyclesListEveryFlowOfTheMix(t *testing.T) {
	names := make([]string, 0, len(cycle.Cycles()))
	for _, cycle := range cycle.Cycles() {
		names = append(names, cycle.Name)
	}

	assert.Equal(t, []string{"thread", "terminal", "tree", "git", "reconnect"}, names)
}
