package engine

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDieWithOwnerSignalsTheEngineWhenTheTestProcessDies(t *testing.T) {
	attr := dieWithOwner()
	require.True(t, attr.Setpgid)
	require.Equal(t, syscall.SIGTERM, attr.Pdeathsig)
}
