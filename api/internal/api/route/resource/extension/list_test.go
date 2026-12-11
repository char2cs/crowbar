package extension_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestListAnswers(t *testing.T) {
	tests := []struct {
		name       string
		views      []model.ExtensionView
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "rows carry state and reason",
			views:      []model.ExtensionView{{ID: "git", Desired: "on", State: "crashed", Reason: "trap", Version: "1.0.0", Digest: "d"}},
			wantStatus: http.StatusOK,
			wantBody:   `"id":"git","desired":"on","state":"crashed","reason":"trap"`,
		},
		{
			name:       "no extensions is an empty list",
			views:      []model.ExtensionView{},
			wantStatus: http.StatusOK,
			wantBody:   `"data":`,
		},
		{
			name:       "failure is internal",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   "boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.installs.views = tt.views
			r.installs.err = tt.err

			rec := r.serve(t, http.MethodGet, "/extensions", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
