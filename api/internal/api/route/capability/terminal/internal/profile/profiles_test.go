package profile_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

func TestReadProfiles(t *testing.T) {
	t.Parallel()
	zsh := terminalview.ProfileView{ID: "p1", Name: "zsh", StartupCommands: []string{}}
	cases := []struct {
		name     string
		fake     fakeAccess
		path     string
		status   int
		wantBody string
	}{
		{
			name:     "list returns the profiles",
			fake:     fakeAccess{profiles: []terminalview.ProfileView{zsh}},
			path:     "/v1/terminal/profiles",
			status:   http.StatusOK,
			wantBody: `{"success":true,"data":[{"id":"p1","name":"zsh","startupCommands":[]}]}`,
		},
		{
			name:   "list failure is reported",
			fake:   fakeAccess{readErr: errBoom},
			path:   "/v1/terminal/profiles",
			status: http.StatusInternalServerError,
		},
		{
			name:     "get returns the profile",
			fake:     fakeAccess{profiles: []terminalview.ProfileView{zsh}},
			path:     "/v1/terminal/profiles/p1",
			status:   http.StatusOK,
			wantBody: `{"success":true,"data":{"id":"p1","name":"zsh","startupCommands":[]}}`,
		},
		{
			name:   "get of a missing profile is not found",
			fake:   fakeAccess{},
			path:   "/v1/terminal/profiles/p9",
			status: http.StatusNotFound,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := tc.fake
			rec := do(newRouter(&fake), http.MethodGet, tc.path, "")
			requireResponse(t, rec, tc.status, tc.wantBody)
		})
	}
}
