package installation_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestAcceptAnswers(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "accepted", wantStatus: http.StatusOK, wantBody: `"id":"quiver"`},
		{
			name:       "nothing waiting",
			err:        problem.New(problem.NotFound, "no staged update"),
			wantStatus: http.StatusNotFound,
			wantBody:   "no staged update",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.installs.err = tt.err

			rec := r.serve(t, http.MethodPost, "/extensions/quiver/accept", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"quiver by local"}, r.installs.accepted)
		})
	}
}
