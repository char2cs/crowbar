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
		safeMode   model.SafeModeView
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "rows carry state and reason",
			views:      []model.ExtensionView{{ID: "git", Desired: "on", State: "crashed", Reason: "trap", Version: "1.0.0", Digest: "d"}},
			wantStatus: http.StatusOK,
			wantBody:   `"extensions":[{"id":"git","desired":"on","state":"crashed","reason":"trap"`,
		},
		{
			name:       "rows carry the install id",
			views:      []model.ExtensionView{{ID: "git", InstallID: "install-1"}},
			wantStatus: http.StatusOK,
			wantBody:   `"installId":"install-1"`,
		},
		{
			name:       "safe mode names the blamed ids beside the list",
			views:      []model.ExtensionView{},
			safeMode:   model.SafeModeView{Active: true, Blamed: []string{"git"}},
			wantStatus: http.StatusOK,
			wantBody:   `"safeMode":{"active":true,"blamed":["git"]}`,
		},
		{
			name:       "no extensions is an empty list",
			views:      []model.ExtensionView{},
			wantStatus: http.StatusOK,
			wantBody:   `"extensions":[]`,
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
			r.reader.safeMode = tt.safeMode

			rec := r.serve(t, http.MethodGet, "/extensions", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
