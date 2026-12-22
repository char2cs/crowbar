package lsp_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestOutlineRoutes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"data":[1,2]}`)
	runRoutes(t, []routeCase{
		{name: "semanticTokens", method: http.MethodPost, path: "/semanticTokens", body: `{"path":"a.go","previousResultId":"r1"}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "semanticTokens without path", method: http.MethodPost, path: "/semanticTokens", body: `{"previousResultId":"r1"}`, status: http.StatusBadRequest},
		{name: "semanticTokensRange", method: http.MethodPost, path: "/semanticTokensRange", body: `{"path":"a.go","range":{}}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "documentSymbol", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"data":[1,2]}`},
		{name: "documentSymbol failure", method: http.MethodPost, path: "/documentSymbol", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
