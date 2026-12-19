package session_test

import (
	"net/http"
	"testing"
)

func TestSyncAcknowledgementIsOK(t *testing.T) {
	t.Parallel()
	runRoutes(t, []routeCase{
		{name: "did close acknowledges", method: http.MethodPost, path: "/didClose", body: `{"path":"a.go"}`, status: http.StatusOK, data: `{"ok":true}`},
		{name: "did save failure is not acknowledged", method: http.MethodPost, path: "/didSave", body: `{"path":"a.go"}`, fake: fakeAccess{err: errBoom}, status: http.StatusInternalServerError},
	})
}
