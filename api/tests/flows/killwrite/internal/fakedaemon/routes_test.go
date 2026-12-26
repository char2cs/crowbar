package fakedaemon_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestRoutes_ReportHealth(t *testing.T) {
	recorder := testkit.Call(t, fakedaemon.Routes(testkit.NewDaemon(t)), http.MethodGet, "/v1/health", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, map[string]string{"status": fakedaemon.HealthOK}, testkit.Data[map[string]string](t, recorder))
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
		{name: "refused action", flags: []string{serving.Refuse}, method: http.MethodPost, path: "/v1/ext/git/action", body: `{}`, status: http.StatusConflict},
		{name: "bad body", method: http.MethodPost, path: "/v1/extensions", body: `{`, status: http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.status, testkit.Call(t, fakedaemon.Routes(testkit.NewDaemon(t, tc.flags...)), tc.method, tc.path, tc.body).Code)
		})
	}
}

func TestRoutes_ArmCountsCommitsFromZero(t *testing.T) {
	d := testkit.NewDaemon(t)
	d.Store.Count = 5

	recorder := testkit.Call(t, fakedaemon.Routes(d), http.MethodPost, "/testhooks/exit", `{"commit":7}`)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, 7, d.Store.Armed)
	require.Zero(t, d.Store.Count)
}

func TestRoutes_ListNoOperations(t *testing.T) {
	recorder := testkit.Call(t, fakedaemon.Routes(testkit.NewDaemon(t)), http.MethodGet, "/v1/operations", "")

	require.Empty(t, testkit.Data[[]any](t, recorder))
}
