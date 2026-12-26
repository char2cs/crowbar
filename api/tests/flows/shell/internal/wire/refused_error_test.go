package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

func TestRefusedErrorNamesTheOperationAndTheReason(t *testing.T) {
	var err error = &wire.RefusedError{Op: "keys", Message: "not a key chord"}
	var refused *wire.RefusedError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "shell: driver refused keys: not a key chord", err.Error())
}
