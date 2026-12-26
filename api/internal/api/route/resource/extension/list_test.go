package extension_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
)

func TestListAnswers(t *testing.T) {
	tests := []struct {
		name       string
		views      []extensionview.View
		safeMode   extensionview.SafeModeView
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "rows carry state and reason",
			views:      []extensionview.View{{ID: "git", Desired: "on", State: "crashed", Reason: "trap", Version: "1.0.0", Digest: "d"}},
			wantStatus: http.StatusOK,
			wantBody:   `"extensions":[{"id":"git","desired":"on","state":"crashed","reason":"trap"`,
		},
		{
			name:       "rows carry the install id",
			views:      []extensionview.View{{ID: "git", InstallID: "install-1"}},
			wantStatus: http.StatusOK,
			wantBody:   `"installId":"install-1"`,
		},
		{
			name: "rows carry author, adds and tools",
			views: []extensionview.View{{
				ID:     "git",
				Author: "Crowbar",
				Adds: []extensionview.Add{
					{Kind: "ide-tab", Title: "Review"},
					{Kind: "view", Title: "graph"},
					{Kind: "command", Title: "Commit"},
					{Kind: "modal", Title: "Discard"},
					{Kind: "setting-page", Title: "ui/index.html#settings"},
					{Kind: "folder", Title: "owner"},
					{Kind: "decoration", Title: "badge"},
				},
				Tools: []extensionview.Tool{{Name: "crw_git/status", Description: "Shows status"}},
			}},
			wantStatus: http.StatusOK,
			wantBody: `"author":"Crowbar","adds":[{"kind":"ide-tab","title":"Review"},{"kind":"view","title":"graph"},` +
				`{"kind":"command","title":"Commit"},{"kind":"modal","title":"Discard"},` +
				`{"kind":"setting-page","title":"ui/index.html#settings"},{"kind":"folder","title":"owner"},` +
				`{"kind":"decoration","title":"badge"}],"tools":[{"name":"crw_git/status","description":"Shows status"}]`,
		},
		{
			name:       "safe mode names the blamed ids beside the list",
			views:      []extensionview.View{},
			safeMode:   extensionview.SafeModeView{Active: true, Blamed: []string{"git"}},
			wantStatus: http.StatusOK,
			wantBody:   `"safeMode":{"active":true,"blamed":["git"]}`,
		},
		{
			name:       "no extensions is an empty list",
			views:      []extensionview.View{},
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
