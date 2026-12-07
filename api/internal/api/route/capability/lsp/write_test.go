package lsp_test

import (
	"encoding/json"
	"net/http"
	"testing"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestWritersEncodeResults(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "empty raw result is null", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, status: http.StatusOK, data: "null"},
		{name: "raw result passes through", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{raw: json.RawMessage(`[1]`)}, status: http.StatusOK, data: `[1]`},
		{name: "nil locations are an empty list", method: http.MethodPost, path: "/references", body: positionBody, status: http.StatusOK, data: "[]"},
		{name: "value result", method: http.MethodPost, path: "/restart", body: `{"path":"a.go"}`, fake: fakeAccess{status: domlsp.ServerStatus{State: domlsp.ServerRunning}}, status: http.StatusOK, data: `{"state":"running"}`},
		{name: "error is a failure envelope", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
