package permission_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestApproveAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantBody   string
		wantCalls  []decision
	}{
		{
			name:       "approves the grant named by extension and grant",
			body:       `{"extension":"git","grant":"process:git"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"id":"git:process:git"`,
			wantCalls:  []decision{{id: "git:process:git", client: "local"}},
		},
		{
			name:       "malformed body is invalid",
			body:       `nope`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "approve body must be",
		},
		{
			name:       "missing extension is invalid",
			body:       `{"grant":"process:git"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "approve body must be",
		},
		{
			name:       "missing grant is invalid",
			body:       `{"extension":"git"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "approve body must be",
		},
		{
			name:       "unknown grant is invalid",
			body:       `{"extension":"git","grant":"net:evil.test"}`,
			err:        problem.New(problem.NotFound, "unknown grant"),
			wantStatus: http.StatusBadRequest,
			wantBody:   "unknown grant",
			wantCalls:  []decision{{id: "git:net:evil.test", client: "local"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.approvals.err = tt.err

			rec := r.serve(t, http.MethodPost, "/permissions", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantCalls, r.approvals.approved)
		})
	}
}
