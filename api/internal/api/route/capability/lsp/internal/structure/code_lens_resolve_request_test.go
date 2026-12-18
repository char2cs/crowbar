package structure_test

import (
	"net/http"
	"testing"
)

func TestCodeLensResolveRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and lens", method: http.MethodPost, path: "/codeLensResolve", body: `{"path":"a.go","lens":{"range":{}}}`, status: http.StatusOK, data: "null"},
		{name: "lens is required", method: http.MethodPost, path: "/codeLensResolve", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
	})
}
