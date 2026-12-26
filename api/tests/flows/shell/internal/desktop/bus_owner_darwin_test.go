package desktop

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDieWithShellKeepsTheBusInItsOwnGroup(t *testing.T) {
	require.True(t, dieWithShell().Setpgid)
}
