package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestExitError(t *testing.T) {
	err := error(&spawn.ExitError{Code: 7})

	require.ErrorIs(t, err, spawn.ErrCommandFailed)
	var target *spawn.ExitError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, 7, target.Code)
	assert.Equal(t, "agents: provider command failed (exit 7)", err.Error())
}
