package file_test

import (
	"net/http"
	"testing"

	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func TestDeleteRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodDelete, []routeCase{
		{
			name:   "path from the body",
			target: threadURL,
			body:   `{"path":"a"}`,
			status: http.StatusOK,
			want:   `{"success":true,"data":{"id":"a"}}`,
			calls:  []string{"delete t1 a"},
		},
		{
			name:   "path from the query when the body is empty",
			target: spaceURL + "?path=q",
			status: http.StatusOK,
			calls:  []string{"delete s1 q"},
		},
		{
			name:   "query wins when the body has no path",
			target: threadURL + "?path=q",
			body:   `{}`,
			status: http.StatusOK,
			calls:  []string{"delete t1 q"},
		},
		{
			name:   "no path anywhere",
			target: threadURL,
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"path is required"}`,
		},
		{
			name:   "refusal",
			target: threadURL,
			body:   `{"path":"a"}`,
			access: fakeAccess{err: fileaccess.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"delete t1 a"},
		},
	})
}
