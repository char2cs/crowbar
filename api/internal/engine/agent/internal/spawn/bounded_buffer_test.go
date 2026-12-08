package spawn_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestRunner_Run_OutputAtExactlyTheCeilingIsAccepted(t *testing.T) {
	payload := strings.Repeat("a", 64)
	runner := helperRunner(t, "stdout", payload, spawn.RunnerOptions{MaxStdout: len(payload)})

	out, err := runner.Run(context.Background(), nil)

	require.NoError(t, err)
	assert.Equal(t, payload, string(out))
}

func TestRunner_Run_OneByteOverTheCeilingIsRefusedWithNoOutput(t *testing.T) {
	payload := strings.Repeat("a", 65)
	runner := helperRunner(t, "stdout", payload, spawn.RunnerOptions{MaxStdout: len(payload) - 1})

	out, err := runner.Run(context.Background(), nil)

	require.ErrorIs(t, err, spawn.ErrOutputLimit)
	assert.Nil(t, out)
}
