package owner

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupTiesTheEngineToItsOwner(t *testing.T) {
	attr := Group()

	require.True(t, attr.Setpgid)
	require.Equal(t, syscall.SIGTERM, attr.Pdeathsig)
}
