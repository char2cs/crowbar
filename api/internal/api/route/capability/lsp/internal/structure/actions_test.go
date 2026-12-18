package structure_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestActionsRoutes(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`[{"title":"fix"}]`)
	runRoutes(t, []routeCase{
		{name: "codeAction", method: http.MethodPost, path: "/codeAction", body: `{"path":"a.go","range":{},"diagnostics":[]}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `[{"title":"fix"}]`},
		{name: "codeAction without path", method: http.MethodPost, path: "/codeAction", body: `{}`, status: http.StatusBadRequest},
		{name: "codeLens", method: http.MethodPost, path: "/codeLens", body: `{"path":"a.go"}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `[{"title":"fix"}]`},
		{name: "codeLensResolve", method: http.MethodPost, path: "/codeLensResolve", body: `{"path":"a.go","lens":{"range":{}}}`, fake: fakeAccess{raw: raw}, status: http.StatusOK, data: `[{"title":"fix"}]`},
		{name: "codeLensResolve without lens", method: http.MethodPost, path: "/codeLensResolve", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
		{name: "codeLens failure", method: http.MethodPost, path: "/codeLens", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
