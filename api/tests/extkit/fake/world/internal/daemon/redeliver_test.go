package daemon_test

import (
	"net/http"
	"testing"
)

func TestCauses(t *testing.T) {
	folder := map[string]string{"id": "mine"}
	file := map[string]string{"path": "a.txt"}
	requireSteps(t, []step{
		{name: "create a folder", method: http.MethodPost, path: "/v1/spaces/s1/folders", body: folder, wantStatus: http.StatusOK},
		{name: "create it again", method: http.MethodPost, path: "/v1/spaces/s1/folders", body: folder, wantStatus: http.StatusConflict},
		{name: "write a file", method: http.MethodPost, path: "/v1/spaces/s1/files", body: file, wantStatus: http.StatusOK},
		{name: "write it again", method: http.MethodPost, path: "/v1/spaces/s1/files", body: file, wantStatus: http.StatusConflict},
		{name: "delete an unknown folder", method: http.MethodDelete, path: "/v1/spaces/s1/folders/gone", wantStatus: http.StatusNotFound},
		{name: "rename an unknown thread", method: http.MethodPost, path: "/v1/spaces/s1/threads/gone/rename", wantStatus: http.StatusNotFound},
	})
}
