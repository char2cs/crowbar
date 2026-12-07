package lsp_test

import (
	"net/http"
	"testing"
)

func TestPositionRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and position", method: http.MethodPost, path: "/hover", body: positionBody, status: http.StatusOK, data: "null"},
		{name: "position may be omitted", method: http.MethodPost, path: "/hover", body: `{"path":"a.go"}`, status: http.StatusOK, data: "null"},
		{name: "path is required", method: http.MethodPost, path: "/hover", body: `{"position":{"line":1}}`, status: http.StatusBadRequest},
	})
}
