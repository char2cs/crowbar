package daemon_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/internal/daemon"
)

func TestDaemonServesRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   string
	}{
		{name: "health", method: http.MethodGet, path: "/v1/health", want: `"status":"ok"`},
		{name: "extensions", method: http.MethodGet, path: "/v1/extensions", want: `"extensions"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			served := daemon.New(t.TempDir(), "")
			served.Boot()
			srv := httptest.NewServer(served.Routes())
			defer srv.Close()
			req, err := http.NewRequestWithContext(t.Context(), tc.method, srv.URL+tc.path, http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), tc.want) {
				t.Fatalf("body = %s, want it to contain %s", body, tc.want)
			}
			served.Shutdown()
		})
	}
}
