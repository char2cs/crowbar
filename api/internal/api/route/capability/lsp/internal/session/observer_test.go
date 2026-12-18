package session_test

import (
	"net/http"
	"testing"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestObserverRoutes(t *testing.T) {
	t.Parallel()
	status := domlsp.ServerStatus{LanguageID: "go", Command: "gopls", State: domlsp.ServerRunning}
	diags := []domlsp.Diagnostic{{}}
	runRoutes(t, []routeCase{
		{name: "didClose", method: http.MethodPost, path: "/didClose", body: `{"path":"a.go"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "diagnostics", method: http.MethodGet, path: "/diagnostics", fake: fakeAccess{diags: diags}, status: http.StatusOK, data: mustJSON(t, domlsp.DiagnosticsEvent{WsID: threadID, Diagnostics: diags})},
		{name: "diagnostics failure", method: http.MethodGet, path: "/diagnostics", fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
		{name: "status", method: http.MethodGet, path: "/status?path=a.go", fake: fakeAccess{status: status}, status: http.StatusOK, data: mustJSON(t, status)},
		{name: "status without path", method: http.MethodGet, path: "/status", status: http.StatusBadRequest},
	})
}
