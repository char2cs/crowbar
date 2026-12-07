package lsp_test

import (
	"net/http"
	"testing"
)

func TestBindRejectsMalformedBodies(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "truncated json", method: http.MethodPost, path: "/completion", body: `{"path":`, status: http.StatusBadRequest},
		{name: "wrong json type", method: http.MethodPost, path: "/completion", body: `"a.go"`, status: http.StatusBadRequest},
		{name: "valid body binds", method: http.MethodPost, path: "/completion", body: positionBody, status: http.StatusOK, data: "null"},
	})
}
