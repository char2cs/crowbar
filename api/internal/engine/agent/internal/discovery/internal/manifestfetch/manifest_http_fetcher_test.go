package manifestfetch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveManifest(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(manifestHandler))
	t.Cleanup(server.Close)
	return server
}

func manifestHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/ok" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = w.Write([]byte("body"))
}

func TestManifestHTTPFetcher_ReturnsTheBodyOfA200(t *testing.T) {
	server := serveManifest(t)

	got, err := manifestfetch.NewManifestHTTPFetcher(server.Client()).Fetch(context.Background(), server.URL+"/ok")

	require.NoError(t, err)
	assert.Equal(t, "body", string(got))
}

func TestManifestHTTPFetcher_FailuresAreErrors(t *testing.T) {
	server := serveManifest(t)
	cases := map[string]string{
		"a 404":               server.URL + "/gone",
		"an empty url":        "",
		"an unreachable host": "http://127.0.0.1:1/x",
		"a malformed url":     "http://[::1",
	}
	for name, url := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := manifestfetch.NewManifestHTTPFetcher(server.Client()).Fetch(context.Background(), url)

			assert.Error(t, err)
		})
	}
}

var (
	_ provider.ModelInventory  = (*modelcatalog.Inventory)(nil)
	_ provider.EffortInventory = (*modelcatalog.Inventory)(nil)
)
