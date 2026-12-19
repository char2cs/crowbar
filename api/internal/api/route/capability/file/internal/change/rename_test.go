package change_test

import (
	"net/http"
	"testing"

	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func TestRenameRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodPatch, []routeCase{
		{
			name:   "renames",
			target: threadURL,
			body:   `{"path":"a","newPath":"b"}`,
			status: http.StatusOK,
			want:   `{"success":true,"data":{"id":"b"}}`,
			calls:  []string{"rename t1 a b"},
		},
		{
			name:   "space scope",
			target: spaceURL,
			body:   `{"path":"a","newPath":"b"}`,
			status: http.StatusOK,
			calls:  []string{"rename s1 a b"},
		},
		{
			name:   "missing new path",
			target: threadURL,
			body:   `{"path":"a"}`,
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"path and newPath are required"}`,
		},
		{
			name:   "malformed body",
			target: threadURL,
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "refusal",
			target: threadURL,
			body:   `{"path":"a","newPath":"b"}`,
			access: fakeAccess{err: fileaccess.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"rename t1 a b"},
		},
	})
}
