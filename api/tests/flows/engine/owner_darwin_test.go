package engine

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDieWithOwnerKeepsTheEngineInItsOwnGroup(t *testing.T) {
	require.True(t, dieWithOwner().Setpgid)
}
