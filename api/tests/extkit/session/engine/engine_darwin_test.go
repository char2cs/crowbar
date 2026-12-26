package engine

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOwnGroupKeepsTheEngineInItsOwnGroup(t *testing.T) {
	require.True(t, ownGroup().Setpgid)
}
