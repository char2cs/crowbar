package cli_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
)

func TestExitError(t *testing.T) {
	err := error(&cli.ExitError{Args: []string{"ext", "install"}, Code: 10, Stderr: "bad"})
	require.ErrorIs(t, err, cli.ErrCLIExit)
	require.Equal(t, "crowbar [ext install] exited 10: bad", err.Error())
}
