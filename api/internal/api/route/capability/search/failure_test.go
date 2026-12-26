package search_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSearchFailure(t *testing.T) {
	t.Parallel()
	errBoom := errors.New("ripgrep: /repo/secret.env: permission denied")
	tests := []struct {
		name   string
		body   string
		access fakeAccess
		status int
		want   string
		errMsg string
	}{
		{
			name:   "problem error keeps its status",
			body:   `{"query":"("}`,
			access: fakeAccess{err: problem.New(problem.InvalidArgument, "invalid search pattern")},
			status: http.StatusBadRequest,
			errMsg: "invalid search pattern",
		},
		{
			name:   "internal error is not leaked",
			body:   `{"query":"fmt"}`,
			access: fakeAccess{err: errBoom},
			status: http.StatusInternalServerError,
			want:   `{"success":false,"code":"internal","error":"search failed"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := tc.access
			rec := send(newRouter(&access), http.MethodPost, threadURL+"/search", tc.body)
			requireResponse(t, rec, tc.status, tc.want, tc.errMsg)
		})
	}
}
