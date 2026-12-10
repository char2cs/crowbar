package shell

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDieWithShellKeepsTheBusInItsOwnGroupAndTiesItToTheOwner(t *testing.T) {
	attr := dieWithShell()
	require.True(t, attr.Setpgid)
	require.Equal(t, syscall.SIGTERM, attr.Pdeathsig)
}
