package identity_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan/internal/identity"
)

const startTimeIndex = 19

func TestCarriesKernelBootID(t *testing.T) {
	want, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	require.NoError(t, err)

	process, _, err := identity.Capture(os.Getpid())

	require.NoError(t, err)
	require.Equal(t, strings.TrimSpace(string(want)), process.Boot)
}

func TestCarriesLeaderStartTime(t *testing.T) {
	process, _, err := identity.Capture(os.Getpid())
	require.NoError(t, err)

	data, err := os.ReadFile("/proc/" + strconv.Itoa(process.Group) + "/stat")
	require.NoError(t, err)
	text := string(data)
	fields := strings.Fields(text[strings.LastIndex(text, ")")+1:])
	require.Equal(t, fields[startTimeIndex], process.Start)
}
