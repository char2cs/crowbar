package navigation_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func TestNavigatorRoutes(t *testing.T) {
	t.Parallel()
	locs := []span.Location{{FilePath: "b.go"}}
	workspaceEdit := edit.WorkspaceEdit{Changes: map[string][]edit.TextEdit{}}
	runRoutes(t, []routeCase{
		{name: "definition", method: http.MethodPost, path: "/definition", body: positionBody, fake: fakeAccess{locs: locs}, status: http.StatusOK, data: mustJSON(t, locs)},
		{name: "references without locations", method: http.MethodPost, path: "/references", body: positionBody, status: http.StatusOK, data: "[]"},
		{name: "rename", method: http.MethodPost, path: "/rename", body: `{"path":"a.go","position":{"line":1,"character":2},"newName":"b"}`, fake: fakeAccess{edit: workspaceEdit}, status: http.StatusOK, data: mustJSON(t, workspaceEdit)},
		{name: "rename without new name", method: http.MethodPost, path: "/rename", body: positionBody, status: http.StatusBadRequest},
		{name: "definition failure", method: http.MethodPost, path: "/definition", body: positionBody, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
