package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestLeftoverError(t *testing.T) {
	err := error(&engine.LeftoverError{Members: []engine.Member{
		{PID: 7, Command: "sleep 9"},
		{PID: 8, Command: "git gc"},
	}})
	require.ErrorIs(t, err, engine.ErrLeftoverProcesses)
	require.EqualError(t, err, "engine: processes outlived the engine: 7 sleep 9; 8 git gc")
}
