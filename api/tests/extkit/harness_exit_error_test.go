package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestExitError(t *testing.T) {
	err := error(&extkit.HarnessExitError{Args: []string{"ext", "install"}, Code: 10, Stderr: "bad"})
	require.ErrorIs(t, err, extkit.ErrCLIExit)
	require.Equal(t, "crowbar [ext install] exited 10: bad", err.Error())
}
