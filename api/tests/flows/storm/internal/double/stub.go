package double

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

func RequireEveryError(
	t *testing.T,
	err error,
	wants []error,
) {
	t.Helper()
	if len(wants) == 0 {
		require.NoError(t, err)
		return
	}
	for _, want := range wants {
		require.ErrorIs(t, err, want)
	}
}

func NoArgs(
	scene.World,
) map[string]any {
	return nil
}

func FixedDir() (
	string,
	error,
) {
	return "/tmp/dir", nil
}
