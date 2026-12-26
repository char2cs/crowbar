package session_test

import (
	"net/http"
	"testing"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestLifecycleRoutes(t *testing.T) {
	t.Parallel()
	status := domlsp.ServerStatus{LanguageID: "go", State: domlsp.ServerStopped}
	runRoutes(t, []routeCase{
		{name: "restart", method: http.MethodPost, path: "/restart", body: `{"path":"a.go"}`, fake: fakeAccess{status: status}, status: http.StatusOK, data: mustJSON(t, status)},
		{name: "restart failure", method: http.MethodPost, path: "/restart", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
		{name: "restart without path", method: http.MethodPost, path: "/restart", body: `{}`, status: http.StatusBadRequest},
	})
}
