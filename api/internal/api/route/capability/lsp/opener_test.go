package lsp_test

import (
	"net/http"
	"testing"
)

func TestOpenerRoutes(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "didOpen", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go","languageId":"go","text":"package a"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didOpen without language", method: http.MethodPost, path: "/didOpen", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
		{name: "didChange", method: http.MethodPost, path: "/didChange", body: `{"path":"a.go","text":"package b"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didSave", method: http.MethodPost, path: "/didSave", body: `{"path":"a.go"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "didSave failure", method: http.MethodPost, path: "/didSave", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
