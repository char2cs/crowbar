package change_test

import (
	"net/http"
	"testing"

	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func TestCopyRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodPost, []routeCase{
		{
			name:   "copies",
			target: threadURL + "/copy",
			body:   `{"sourcePath":"a","destPath":"b"}`,
			status: http.StatusCreated,
			want:   `{"success":true,"data":{"id":"b"}}`,
			calls:  []string{"copy t1 a b"},
		},
		{
			name:   "space scope",
			target: spaceURL + "/copy",
			body:   `{"sourcePath":"a","destPath":"b"}`,
			status: http.StatusCreated,
			calls:  []string{"copy s1 a b"},
		},
		{
			name:   "missing destination",
			target: threadURL + "/copy",
			body:   `{"sourcePath":"a"}`,
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"sourcePath and destPath are required"}`,
		},
		{
			name:   "malformed body",
			target: threadURL + "/copy",
			body:   `[`,
			status: http.StatusBadRequest,
		},
		{
			name:   "refusal",
			target: threadURL + "/copy",
			body:   `{"sourcePath":"a","destPath":"b"}`,
			access: fakeAccess{err: fileaccess.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"copy t1 a b"},
		},
	})
}
