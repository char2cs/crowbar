package daemon_test

import (
	"net/http"
	"testing"
)

func TestDaemonServesRoutes(t *testing.T) {
	requireSteps(t, []step{
		{name: "health", method: http.MethodGet, path: "/v1/health", wantStatus: http.StatusOK, wantBody: `"status":"ok"`},
		{name: "extensions", method: http.MethodGet, path: "/v1/extensions", wantStatus: http.StatusOK, wantBody: `"extensions"`},
	})
}
