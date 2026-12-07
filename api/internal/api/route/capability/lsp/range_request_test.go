package lsp_test

import (
	"net/http"
	"testing"
)

func TestRangeRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and range", method: http.MethodPost, path: "/semanticTokensRange", body: `{"path":"a.go","range":{"start":{"line":0,"character":0},"end":{"line":2,"character":0}}}`, status: http.StatusOK, data: "null"},
		{name: "path is required", method: http.MethodPost, path: "/semanticTokensRange", body: `{"range":{}}`, status: http.StatusBadRequest},
		{name: "malformed body", method: http.MethodPost, path: "/semanticTokensRange", body: `{"path":`, status: http.StatusBadRequest},
	})
}
