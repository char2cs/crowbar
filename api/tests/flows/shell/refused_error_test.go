package shell_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestRefusedErrorNamesTheOperationAndTheReason(t *testing.T) {
	var err error = &shell.RefusedError{Op: "keys", Message: "not a key chord"}
	var refused *shell.RefusedError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "shell: driver refused keys: not a key chord", err.Error())
}
