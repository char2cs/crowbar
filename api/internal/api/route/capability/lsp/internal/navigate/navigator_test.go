package navigate_test

import (
	"net/http"
	"testing"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestNavigatorRoutes(t *testing.T) {
	t.Parallel()
	locs := []domlsp.Location{{FilePath: "b.go"}}
	edit := domlsp.WorkspaceEdit{Changes: map[string][]domlsp.TextEdit{}}
	runRoutes(t, []routeCase{
		{name: "definition", method: http.MethodPost, path: "/definition", body: positionBody, fake: fakeAccess{locs: locs}, status: http.StatusOK, data: mustJSON(t, locs)},
		{name: "references without locations", method: http.MethodPost, path: "/references", body: positionBody, status: http.StatusOK, data: "[]"},
		{name: "rename", method: http.MethodPost, path: "/rename", body: `{"path":"a.go","position":{"line":1,"character":2},"newName":"b"}`, fake: fakeAccess{edit: edit}, status: http.StatusOK, data: mustJSON(t, edit)},
		{name: "rename without new name", method: http.MethodPost, path: "/rename", body: positionBody, status: http.StatusBadRequest},
		{name: "definition failure", method: http.MethodPost, path: "/definition", body: positionBody, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
