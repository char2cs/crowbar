package lsp_test

import (
	"encoding/json"
	"net/http"
	"testing"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestCommanderRoutes(t *testing.T) {
	t.Parallel()
	result := domlsp.CommandResult{Result: json.RawMessage(`"ok"`), Edits: []json.RawMessage{}}
	runRoutes(t, []routeCase{
		{name: "executeCommand", method: http.MethodPost, path: "/executeCommand", body: `{"path":"a.go","command":"organize"}`, fake: fakeAccess{result: result}, status: http.StatusOK, data: mustJSON(t, result)},
		{name: "executeCommand without command", method: http.MethodPost, path: "/executeCommand", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
		{name: "formatting", method: http.MethodPost, path: "/formatting", body: `{"path":"a.go","options":{"tabSize":4,"insertSpaces":true}}`, fake: fakeAccess{raw: json.RawMessage(`[]`)}, status: http.StatusOK, data: `[]`},
		{name: "formatting failure", method: http.MethodPost, path: "/formatting", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
