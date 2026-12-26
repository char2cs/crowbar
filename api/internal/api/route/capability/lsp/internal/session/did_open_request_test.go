package session_test

import (
	"net/http"
	"testing"
)

func TestDidOpenRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and language", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go","languageId":"go"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "language is required", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
		{name: "path is required", method: http.MethodPost, path: "/didOpen", body: `{"languageId":"go"}`, status: http.StatusBadRequest},
	})
}
