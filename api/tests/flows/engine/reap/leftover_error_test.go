package reap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func TestLeftoverError(t *testing.T) {
	err := error(&reap.LeftoverError{Members: []reap.Member{
		{PID: 7, Command: "sleep 9"},
		{PID: 8, Command: "git gc"},
	}})
	require.ErrorIs(t, err, reap.ErrLeftoverProcesses)
	require.EqualError(t, err, "engine: processes outlived the engine: 7 sleep 9; 8 git gc")
}
