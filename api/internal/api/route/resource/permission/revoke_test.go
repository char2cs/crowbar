package permission_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRevokeAnswers(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "revokes the grant", wantStatus: http.StatusOK, wantBody: `"id":"git:process:git"`},
		{
			name:       "unknown grant is not found",
			err:        problem.New(problem.NotFound, "unknown grant"),
			wantStatus: http.StatusNotFound,
			wantBody:   "unknown grant",
		},
		{
			name:       "a failing usecase is an error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `"success":false`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.approvals.err = tt.err

			rec := r.serve(t, http.MethodDelete, "/permissions/git:process:git", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []decision{{id: "git:process:git", client: "local"}}, r.approvals.revoked)
		})
	}
}
