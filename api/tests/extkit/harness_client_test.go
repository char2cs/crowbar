package extkit_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestNewClientRefusesNonUnixAddress(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1:1", "unix://", ""} {
		_, err := extkit.NewHarnessClient(address)
		require.ErrorIs(t, err, extkit.ErrNotUnixAddress, address)
	}
}

func TestClientCall(t *testing.T) {
	ctx, session := openSession(t)
	client, err := extkit.NewHarnessClient(session.Engine().Address())
	require.NoError(t, err)
	defer client.Close()
	require.NoError(t, client.Health(ctx))
	require.NotEmpty(t, client.Socket())

	var status struct{ State string }
	require.NoError(t, client.Call(ctx, http.MethodGet, "/v1/ext/x/status", nil, &status))
	require.Equal(t, "on", status.State)

	err = client.Call(ctx, http.MethodPost, "/v1/ext/x/action", map[string]string{"id": "refused"}, nil)
	var refused *extkit.HarnessCallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, http.StatusConflict, refused.Status)
	require.Equal(t, "conflict", refused.Code)
}

func TestClientCallFailsWhenEngineStopped(t *testing.T) {
	ctx, session := openSession(t)
	client, err := extkit.NewHarnessClient(session.Engine().Address())
	require.NoError(t, err)
	require.NoError(t, session.Engine().Stop(ctx))
	require.Error(t, client.Health(context.WithoutCancel(ctx)))
}
