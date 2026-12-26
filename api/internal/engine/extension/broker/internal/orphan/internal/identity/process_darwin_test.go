package identity_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan/internal/identity"
)

const stampPattern = `^\d+\.\d{6}$`

func TestCarriesKernelBootTime(t *testing.T) {
	process, _, err := identity.Capture(os.Getpid())

	require.NoError(t, err)
	require.Regexp(t, stampPattern, process.Boot)
}

func TestCarriesLeaderStartStamp(t *testing.T) {
	process, _, err := identity.Capture(os.Getpid())

	require.NoError(t, err)
	require.Regexp(t, stampPattern, process.Start)
}
