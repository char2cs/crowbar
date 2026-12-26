package command_test

import (
	"net/http"
	"testing"
)

func TestExecuteCommandRequestBinding(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "path and command", method: http.MethodPost, path: "/executeCommand", body: `{"path":"a.go","command":"organize"}`, status: http.StatusOK, data: `{"result":null,"edits":null}`},
		{name: "command is required", method: http.MethodPost, path: "/executeCommand", body: `{"path":"a.go"}`, status: http.StatusBadRequest},
	})
}
