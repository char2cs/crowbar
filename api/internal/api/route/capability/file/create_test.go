package file_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
)

func TestCreateRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodPost, []routeCase{
		{
			name:   "file by default",
			target: threadURL,
			body:   `{"path":"a.txt"}`,
			status: http.StatusCreated,
			want:   `{"success":true,"data":{"id":"a.txt"}}`,
			calls:  []string{"file t1 a.txt"},
		},
		{
			name:   "dir type",
			target: spaceURL,
			body:   `{"path":"d","type":"dir"}`,
			status: http.StatusCreated,
			calls:  []string{"dir s1 d"},
		},
		{
			name:   "directory type",
			target: threadURL,
			body:   `{"path":"d","type":"directory"}`,
			status: http.StatusCreated,
			calls:  []string{"dir t1 d"},
		},
		{
			name:   "missing path",
			target: threadURL,
			body:   `{"type":"dir"}`,
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"path is required"}`,
		},
		{
			name:   "malformed body",
			target: threadURL,
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "refusal names the extension",
			target: threadURL,
			body:   `{"path":"a.txt"}`,
			access: fakeAccess{err: fileview.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"file t1 a.txt"},
		},
	})
}
