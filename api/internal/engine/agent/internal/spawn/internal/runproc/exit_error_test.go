package runproc_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExitError(t *testing.T) {
	err := error(&runproc.ExitError{Code: 7})

	require.ErrorIs(t, err, runproc.ErrCommandFailed)
	var target *runproc.ExitError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, 7, target.Code)
	assert.Equal(t, "agents: provider command failed (exit 7)", err.Error())
}
