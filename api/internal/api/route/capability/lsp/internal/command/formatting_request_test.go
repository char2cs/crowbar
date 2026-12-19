package command_test

import (
	"net/http"
	"testing"
)

func TestFormattingRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and options", method: http.MethodPost, path: "/formatting", body: `{"path":"a.go","options":{"tabSize":2,"insertSpaces":true}}`, status: http.StatusOK, data: "null"},
		{name: "path is required", method: http.MethodPost, path: "/formatting", body: `{"options":{"tabSize":2}}`, status: http.StatusBadRequest},
	})
}
