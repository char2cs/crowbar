package owner

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupKeepsTheEngineInItsOwnGroup(t *testing.T) {
	require.True(t, Group().Setpgid)
}
