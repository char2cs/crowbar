package exitcheck

import (
	"errors"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func RequireOutcome(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	var exit *exec.ExitError
	switch {
	case want == nil:
		require.NoError(t, err)
	case errors.As(want, &exit):
		require.ErrorAs(t, err, &exit)
	default:
		require.ErrorIs(t, err, want)
	}
}
