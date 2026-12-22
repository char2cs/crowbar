package runner_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"
)

func TestErrors_RefusalsCarryTheirProblemKind(t *testing.T) {
	require.ErrorIs(t, runner.ErrUnauthorized, problem.ErrUnauthorized)
	require.ErrorIs(t, runner.ErrServerNotInjected, problem.ErrNotFound)
}
