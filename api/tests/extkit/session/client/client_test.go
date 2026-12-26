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

func TestCallKeyed(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	tests := []struct {
		name       string
		payload    string
		wantValue  string
		wantStatus int
	}{
		{name: "the result is decoded", payload: `{"id":"ping"}`, wantValue: "did-ping"},
		{name: "a refusal is a call error", payload: `{"id":"refused"}`, wantStatus: http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result struct{ Value string }
			err := sess.Client().CallKeyed(ctx, "/v1/ext/x/action", "key", []byte(tt.payload), &result)
			require.Equal(t, tt.wantValue, result.Value)
			requireStatus(t, err, tt.wantStatus)
		})
	}
}

func requireStatus(
	t *testing.T,
	err error,
	status int,
) {
	t.Helper()
	if status == 0 {
		require.NoError(t, err)
		return
	}
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, status, refused.Status)
}

func TestSameOutcome(t *testing.T) {
	conflict := &client.CallError{Status: http.StatusConflict, Code: "conflict"}
	broken := &client.CallError{Status: http.StatusInternalServerError, Code: "failed"}
	tests := []struct {
		name   string
		first  error
		second error
		want   bool
	}{
		{name: "both succeed", want: true},
		{name: "one fails", first: conflict},
		{name: "the same refusal", first: conflict, second: conflict, want: true},
		{name: "refusals of another code", first: conflict, second: &client.CallError{Status: http.StatusConflict, Code: "taken"}},
		{name: "server failures are never the same", first: broken, second: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, client.SameOutcome(tt.first, tt.second))
		})
	}
}

func TestClientCallFailsWhenEngineStopped(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	caller, err := client.New(sess.Engine().Address())
	require.NoError(t, err)
	require.NoError(t, sess.Engine().Stop(ctx))
	require.Error(t, caller.Health(context.WithoutCancel(ctx)))
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
