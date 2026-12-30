//go:build testhooks

package proxy

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/clock"
)

func unixClient(
	socket string,
) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext: func(
			ctx context.Context,
			_ string,
			_ string,
		) (
			net.Conn,
			error,
		) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}}
}

func send(
	t *testing.T,
	client *http.Client,
	method string,
	path string,
	body string,
) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, "http://crowbar.local"+path, strings.NewReader(body))
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	return response.StatusCode
}

func TestInterpose_ForwardsUntilAFaultIsArmed(
	t *testing.T,
) {
	socket := filepath.Join(t.TempDir(), "e.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusOK)
	}))
	upstream.Listener = listener
	upstream.Start()
	t.Cleanup(upstream.Close)

	t.Setenv("CROWBAR_HOME", t.TempDir())
	advancer, _, _, _ := clock.New()
	announced, err := Interpose(t.Context(), "unix://"+socket, "unix://"+socket, func(next http.Handler) http.Handler { return clock.Route(next, advancer) })
	require.NoError(t, err)
	client := unixClient(strings.TrimPrefix(announced, "unix://"))

	steps := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{name: "forwarded", method: http.MethodGet, path: "/v1/spaces", want: http.StatusOK},
		{name: "armed", method: http.MethodPost, path: "/testhooks/fault", body: `{"op":"GET /v1/spaces/{id}","status":503,"times":2}`, want: http.StatusNoContent},
		{name: "other route unaffected", method: http.MethodPost, path: "/v1/spaces", want: http.StatusOK},
		{name: "first failure", method: http.MethodGet, path: "/v1/spaces/p1", want: http.StatusServiceUnavailable},
		{name: "second failure", method: http.MethodGet, path: "/v1/spaces/p2", want: http.StatusServiceUnavailable},
		{name: "recovered", method: http.MethodGet, path: "/v1/spaces/p3", want: http.StatusOK},
		{name: "refused arm", method: http.MethodPost, path: "/testhooks/fault", body: `{"op":"nonsense","status":503,"times":1}`, want: http.StatusBadRequest},
		{name: "clock advanced", method: http.MethodPost, path: "/testhooks/clock", body: `{"millis":1500}`, want: http.StatusNoContent},
		{name: "clock refuses zero", method: http.MethodPost, path: "/testhooks/clock", body: `{"millis":0}`, want: http.StatusBadRequest},
		{name: "clock needs post", method: http.MethodGet, path: "/testhooks/clock", want: http.StatusBadRequest},
		{name: "arm needs post", method: http.MethodGet, path: "/testhooks/fault", want: http.StatusBadRequest},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			assert.Equal(t, step.want, send(t, client, step.method, step.path, step.body))
		})
	}
}
