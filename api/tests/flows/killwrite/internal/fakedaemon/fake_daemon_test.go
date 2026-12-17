package fakedaemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func newDaemon(
	t *testing.T,
	flags ...string,
) *fakeDaemon {
	t.Helper()
	t.Chdir(t.TempDir())
	behaviour, err := parseBehaviour(strings.Join(append([]string{ScriptName}, flags...), ScriptSplit))
	require.NoError(t, err)
	store, err := loadStore(behaviour)
	require.NoError(t, err)
	return &fakeDaemon{behaviour: behaviour, store: store}
}

func call(
	t *testing.T,
	d *fakeDaemon,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	d.routes().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
	return recorder
}

func data[T any](
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) (
	out T,
) {
	t.Helper()
	var envelope struct {
		Data T `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	return envelope.Data
}

func TestRoutes_ReportHealth(t *testing.T) {
	recorder := call(t, newDaemon(t), http.MethodGet, "/v1/health", "")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, map[string]string{"status": healthOK}, data[map[string]string](t, recorder))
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
		{name: "refused action", flags: []string{FlagRefuse}, method: http.MethodPost, path: "/v1/ext/git/action", body: `{}`, status: http.StatusConflict},
		{name: "bad body", method: http.MethodPost, path: "/v1/extensions", body: `{`, status: http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.status, call(t, newDaemon(t, tc.flags...), tc.method, tc.path, tc.body).Code)
		})
	}
}

func TestRoutes_ArmCountsCommitsFromZero(t *testing.T) {
	d := newDaemon(t)
	d.store.count = 5

	recorder := call(t, d, http.MethodPost, "/testhooks/exit", `{"commit":7}`)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, 7, d.store.armed)
	require.Zero(t, d.store.count)
}

func TestRoutes_ListNoOperations(t *testing.T) {
	recorder := call(t, newDaemon(t), http.MethodGet, "/v1/operations", "")

	require.Empty(t, data[[]any](t, recorder))
}
