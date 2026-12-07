package lsp_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

const positionBody = `{"path":"a.go","position":{"line":1,"character":2}}`

func TestAssistantRoutes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"items":[]}`)
	runRoutes(t, []routeCase{
		{name: "completion", method: http.MethodPost, path: "/completion", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "hover", method: http.MethodPost, path: "/hover", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "signatureHelp", method: http.MethodPost, path: "/signatureHelp", body: positionBody, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `{"items":[]}`},
		{name: "empty result is null", method: http.MethodPost, path: "/hover", body: positionBody, status: http.StatusOK, data: "null"},
		{name: "access failure", method: http.MethodPost, path: "/completion", body: positionBody, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
