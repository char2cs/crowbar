package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func TestNewClientRefusesNonUnixAddress(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1:1", "unix://", ""} {
		_, err := client.New(address)
		require.ErrorIs(t, err, client.ErrNotUnixAddress, address)
	}
}

func TestClientCall(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	caller, err := client.New(sess.Engine().Address())
	require.NoError(t, err)
	defer caller.Close()
	require.NoError(t, caller.Health(ctx))
	require.NotEmpty(t, caller.Socket())

	var status struct{ State string }
	require.NoError(t, caller.Call(ctx, http.MethodGet, "/v1/ext/x/status", nil, &status))
	require.Equal(t, "on", status.State)

	err = caller.Call(ctx, http.MethodPost, "/v1/ext/x/action", map[string]string{"id": "refused"}, nil)
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, http.StatusConflict, refused.Status)
	require.Equal(t, "conflict", refused.Code)
}

func TestClientCallFailsWhenEngineStopped(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	caller, err := client.New(sess.Engine().Address())
	require.NoError(t, err)
	require.NoError(t, sess.Engine().Stop(ctx))
	require.Error(t, caller.Health(context.WithoutCancel(ctx)))
}
