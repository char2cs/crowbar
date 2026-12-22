package permission_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
)

func TestListAnswersGrants(t *testing.T) {
	tests := []struct {
		name       string
		views      []settingsview.GrantView
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name: "grants granted and needing approval",
			views: []settingsview.GrantView{
				{Extension: "git", Capability: "process:git", State: "approved"},
				{Extension: "git", Capability: "net:github.com", State: "needs-approval"},
			},
			wantStatus: http.StatusOK,
			wantBody:   `"capability":"net:github.com"`,
		},
		{
			name:       "no grants is an empty answer",
			wantStatus: http.StatusOK,
			wantBody:   `"success":true`,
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
			r.approvals.views = tt.views
			r.approvals.err = tt.err

			rec := r.serve(t, http.MethodGet, "/permissions", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
