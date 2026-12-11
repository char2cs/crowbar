package file_test

import (
	"errors"
	"net/http"
	"testing"

	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestTreeRoute(t *testing.T) {
	t.Parallel()
	nodes := []fileaccess.Node{{Name: "a.go", Path: "a.go", Type: "file"}}
	runCases(t, http.MethodGet, []routeCase{
		{
			name:   "thread tree defaults to the root",
			target: threadURL + "/tree",
			access: fakeAccess{nodes: nodes},
			status: http.StatusOK,
			want:   `{"success":true,"data":[{"name":"a.go","path":"a.go","type":"file"}]}`,
			calls:  []string{"tree t1 ."},
		},
		{
			name:   "space tree honours the path query",
			target: spaceURL + "/tree?path=src",
			access: fakeAccess{nodes: nodes},
			status: http.StatusOK,
			want:   `{"success":true,"data":[{"name":"a.go","path":"a.go","type":"file"}]}`,
			calls:  []string{"tree s1 src"},
		},
		{
			name:   "no nodes is an empty list",
			target: threadURL + "/tree",
			status: http.StatusOK,
			want:   `{"success":true,"data":[]}`,
			calls:  []string{"tree t1 ."},
		},
		{
			name:   "problem keeps its status",
			target: threadURL + "/tree",
			access: fakeAccess{err: problem.New(problem.NotFound, "thread not found")},
			status: http.StatusNotFound,
			calls:  []string{"tree t1 ."},
		},
		{
			name:   "unknown error is internal",
			target: threadURL + "/tree",
			access: fakeAccess{err: errors.New("disk")},
			status: http.StatusInternalServerError,
			calls:  []string{"tree t1 ."},
		},
	})
}
