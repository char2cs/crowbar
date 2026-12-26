package daemon_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/internal/daemon"
)

func serve(
	t *testing.T,
) func(string, string, any) (int, string) {
	t.Helper()
	served := daemon.New(t.TempDir(), "")
	served.Boot()
	server := httptest.NewServer(served.Routes())
	t.Cleanup(func() {
		server.Close()
		served.Shutdown()
	})
	return func(
		method string,
		path string,
		body any,
	) (
		int,
		string,
	) {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, bytes.NewReader(raw))
		require.NoError(t, err)
		response, err := server.Client().Do(request)
		require.NoError(t, err)
		answer, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		return response.StatusCode, string(answer)
	}
}

type step struct {
	name       string
	method     string
	path       string
	body       any
	wantStatus int
	wantBody   string
}

func requireSteps(
	t *testing.T,
	steps []step,
) {
	t.Helper()
	call := serve(t)
	for _, tt := range steps {
		t.Run(tt.name, func(t *testing.T) {
			status, body := call(tt.method, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, status, body)
			require.Contains(t, body, tt.wantBody)
		})
	}
}

func TestOps(t *testing.T) {
	requireSteps(t, []step{
		{name: "power before install", method: http.MethodPost, path: "/v1/extensions/sample/enable", wantStatus: http.StatusNotFound},
		{name: "install", method: http.MethodPost, path: "/v1/extensions", body: map[string]string{"path": fake.SamplePackage(t, "1.0.0")}, wantStatus: http.StatusOK},
		{name: "enable", method: http.MethodPost, path: "/v1/extensions/sample/enable", wantStatus: http.StatusOK},
		{name: "open a space", method: http.MethodPost, path: "/v1/spaces", body: map[string]string{"path": "/root"}, wantStatus: http.StatusOK, wantBody: `"id":"s1"`},
		{name: "act", method: http.MethodPost, path: "/v1/ext/sample/action", body: map[string]any{"id": "sample.make", "spaceId": "s1"}, wantStatus: http.StatusOK, wantBody: `did-sample.make`},
		{name: "read the tree", method: http.MethodGet, path: "/v1/spaces/s1/tree", wantStatus: http.StatusOK, wantBody: `"ownerKey":"board-"`},
		{name: "close the space", method: http.MethodDelete, path: "/v1/spaces/s1", wantStatus: http.StatusAccepted, wantBody: `"state":"accepted"`},
		{name: "uninstall while it is on", method: http.MethodDelete, path: "/v1/extensions/sample", wantStatus: http.StatusConflict},
		{name: "disable", method: http.MethodPost, path: "/v1/extensions/sample/disable", wantStatus: http.StatusOK},
		{name: "uninstall", method: http.MethodDelete, path: "/v1/extensions/sample", wantStatus: http.StatusOK, wantBody: `"state":"removed"`},
	})
}
