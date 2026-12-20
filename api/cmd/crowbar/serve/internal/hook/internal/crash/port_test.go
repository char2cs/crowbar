//go:build testhooks

package crash

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCrashPortRefusesBeforeTheHostRuns(
	t *testing.T,
) {
	err := (&port{}).Crash(t.Context(), "git")

	require.ErrorIs(t, err, errCrashUnbound)
}
