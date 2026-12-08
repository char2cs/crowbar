package spawn_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestRunner_Run_BudgetIsSharedAcrossCommands(t *testing.T) {
	runner := helperRunner(t, "stdout", strings.Repeat("a", 60), spawn.RunnerOptions{MaxStdout: 100})

	_, first := runner.Run(context.Background(), nil)
	_, second := runner.Run(context.Background(), nil)

	require.NoError(t, first)
	assert.ErrorIs(t, second, spawn.ErrOutputLimit)
}

func TestRunner_Run_StdoutAndStderrHaveSeparateBudgets(t *testing.T) {
	runner := helperRunner(t, "stderr", strings.Repeat("e", 60), spawn.RunnerOptions{MaxStdout: 10, MaxStderr: 100})

	_, err := runner.Run(context.Background(), nil)

	assert.NoError(t, err)
}
