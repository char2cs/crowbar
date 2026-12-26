package runproc_test

import (
	"context"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunner_Run_OutputAtExactlyTheCeilingIsAccepted(t *testing.T) {
	payload := strings.Repeat("a", 64)
	runner := helperRunner(t, "stdout", payload, spawnarg.RunnerOptions{MaxStdout: len(payload)})

	out, err := runner.Run(context.Background(), nil)

	require.NoError(t, err)
	assert.Equal(t, payload, string(out))
}

func TestRunner_Run_OneByteOverTheCeilingIsRefusedWithNoOutput(t *testing.T) {
	payload := strings.Repeat("a", 65)
	runner := helperRunner(t, "stdout", payload, spawnarg.RunnerOptions{MaxStdout: len(payload) - 1})

	out, err := runner.Run(context.Background(), nil)

	require.ErrorIs(t, err, runproc.ErrOutputLimit)
	assert.Nil(t, out)
}
