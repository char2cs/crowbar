package fakedaemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
)

func TestRoutes_ReportHealth(t *testing.T) {
	recorder := daemontest.Call(t, routes(daemontest.New(t)), http.MethodGet, "/v1/health", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, map[string]string{"status": healthOK}, daemontest.Data[map[string]string](t, recorder))
}

func TestRoutes_MapErrorsToStatuses(t *testing.T) {
	tests := []struct {
		name   string
		flags  []string
		method string
		path   string
		body   string
		status int
	}{
		{name: "unknown space", method: http.MethodGet, path: "/v1/spaces/nope/tree", status: http.StatusNotFound},
		{name: "refused action", flags: []string{flags.Refuse}, method: http.MethodPost, path: "/v1/ext/git/action", body: `{}`, status: http.StatusConflict},
		{name: "bad body", method: http.MethodPost, path: "/v1/extensions", body: `{`, status: http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.status, daemontest.Call(t, routes(daemontest.New(t, tc.flags...)), tc.method, tc.path, tc.body).Code)
		})
	}
}

func TestRoutes_ArmCountsCommitsFromZero(t *testing.T) {
	d := daemontest.New(t)
	d.Store.Count = 5

	recorder := daemontest.Call(t, routes(d), http.MethodPost, "/testhooks/exit", `{"commit":7}`)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, 7, d.Store.Armed)
	require.Zero(t, d.Store.Count)
}

func TestRoutes_ListNoOperations(t *testing.T) {
	recorder := daemontest.Call(t, routes(daemontest.New(t)), http.MethodGet, "/v1/operations", "")

	require.Empty(t, daemontest.Data[[]any](t, recorder))
}
