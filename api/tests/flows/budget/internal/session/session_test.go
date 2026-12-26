package session

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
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

func counting(
	looks *int,
	wanted int,
	err error,
) func(context.Context) (bool, error) {
	return func(
		context.Context,
	) (
		bool,
		error,
	) {
		*looks++
		return *looks == wanted, err
	}
}

func TestUntil(t *testing.T) {
	boom := errors.New("boom")
	looks := 0
	tests := []struct {
		name    string
		look    func(context.Context) (bool, error)
		wantErr error
	}{
		{name: "waits for the sight", look: counting(&looks, 3, nil)},
		{name: "reports a failing look", look: counting(&looks, 0, boom), wantErr: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, Until(context.Background(), "it", tc.look), tc.wantErr)
		})
	}
}

func TestUntilGivesUpWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	err := Until(ctx, "it", func(
		context.Context,
	) (
		bool,
		error,
	) {
		cancel()
		return false, nil
	})
	require.ErrorIs(t, err, context.Canceled)
}

func TestResidentOf(t *testing.T) {
	bytes, err := residentOf(t.Context(), os.Getpid())
	require.NoError(t, err)
	require.Greater(t, bytes, int64(kibibyte*kibibyte))
	_, err = residentOf(t.Context(), 0)
	require.Error(t, err)
}

func TestAttachCallsTheEngineAtTheAddress(t *testing.T) {
	server := httptest.NewServer(statusHandler(http.StatusOK))
	t.Cleanup(server.Close)
	open, err := Attach(server.URL, nil, t.TempDir())
	require.NoError(t, err)
	_, err = open.Call(context.Background(), binding.Request{Method: http.MethodGet, Path: "/v1/x"})
	require.NoError(t, err)
	_, err = Attach("://", nil, t.TempDir())
	require.Error(t, err)
}
