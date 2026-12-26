package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func TestCallError(t *testing.T) {
	err := error(&client.CallError{Status: 409, Code: "conflict", Message: "refused"})
	require.ErrorIs(t, err, client.ErrCall)
	var call *client.CallError
	require.ErrorAs(t, err, &call)
	require.Equal(t, "status 409 conflict: refused", err.Error())
}
