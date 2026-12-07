package lsp_test

import (
	"net/http"
	"testing"
)

func TestPathRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path", method: http.MethodPost, path: "/codeLens", body: `{"path":"a.go"}`, status: http.StatusOK, data: "null"},
		{name: "path is required", method: http.MethodPost, path: "/codeLens", body: `{}`, status: http.StatusBadRequest},
	})
}
