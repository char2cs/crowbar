package session_test

import (
	"net/http"
	"testing"
)

func TestDidChangeRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and text", method: http.MethodPost, path: "/didChange", body: `{"path":"a.go","text":"package a"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "path is required", method: http.MethodPost, path: "/didChange", body: `{"text":"package a"}`, status: http.StatusBadRequest},
	})
}
