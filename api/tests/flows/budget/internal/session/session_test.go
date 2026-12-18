package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func sessionOn(
	t *testing.T,
	handler http.HandlerFunc,
) *session {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	return &session{api: client.Local(endpoint)}
}

func statusHandler(
	status int,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(status)
	}
}

func TestSessionCall(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr error
	}{
		{name: "ok", status: http.StatusOK},
		{name: "created", status: http.StatusCreated},
		{name: "not found", status: http.StatusNotFound, wantErr: ErrStatus},
		{name: "server error", status: http.StatusInternalServerError, wantErr: ErrStatus},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			open := sessionOn(t, statusHandler(tc.status))
			response, err := open.Call(context.Background(), binding.Request{Method: http.MethodGet, Path: "/v1/x"})
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.status, response.Status)
		})
	}
}

func TestSessionTimedMeasuresASuccessfulCall(t *testing.T) {
	open := sessionOn(t, statusHandler(http.StatusOK))
	elapsed, err := open.Timed(context.Background(), binding.Request{Method: http.MethodGet, Path: "/v1/x"})
	require.NoError(t, err)
	require.Positive(t, elapsed)
}

func TestSessionTimedFailsOnABadStatus(t *testing.T) {
	open := sessionOn(t, statusHandler(http.StatusBadGateway))
	elapsed, err := open.Timed(context.Background(), binding.Request{Method: http.MethodGet, Path: "/v1/x"})
	require.ErrorIs(t, err, ErrStatus)
	require.Zero(t, elapsed)
}
