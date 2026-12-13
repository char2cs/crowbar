package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestCallError(t *testing.T) {
	err := error(&extkit.HarnessCallError{Status: 409, Code: "conflict", Message: "refused"})
	require.ErrorIs(t, err, extkit.ErrCall)
	var call *extkit.HarnessCallError
	require.ErrorAs(t, err, &call)
	require.Equal(t, "status 409 conflict: refused", err.Error())
}
