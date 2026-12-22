package navigation_test

import (
	"net/http"
	"testing"
)

func TestRenameRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and new name", method: http.MethodPost, path: "/rename", body: `{"path":"a.go","newName":"b"}`, status: http.StatusOK, data: `{"changes":null}`},
		{name: "path is required", method: http.MethodPost, path: "/rename", body: `{"newName":"b"}`, status: http.StatusBadRequest},
	})
}
