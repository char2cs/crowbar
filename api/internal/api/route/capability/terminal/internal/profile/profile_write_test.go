package profile_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

func TestWriteProfiles(t *testing.T) {
	t.Parallel()
	zsh := terminalview.ProfileView{ID: "p1", Name: "zsh", StartupCommands: []string{}}
	known := []terminalview.ProfileView{zsh}
	cases := []struct {
		name        string
		fake        fakeAccess
		method      string
		path        string
		body        string
		status      int
		wantBody    string
		wantWritten terminalview.ProfileView
		wantDeleted string
	}{
		{
			name:        "create generates an id",
			method:      http.MethodPost,
			path:        "/v1/terminal/profiles",
			body:        `{"name":"zsh","startupCommands":[]}`,
			status:      http.StatusCreated,
			wantBody:    `{"success":true,"data":{"id":"generated","name":"zsh","startupCommands":[]}}`,
			wantWritten: terminalview.ProfileView{Name: "zsh", StartupCommands: []string{}},
		},
		{
			name:        "create keeps an explicit id",
			method:      http.MethodPost,
			path:        "/v1/terminal/profiles",
			body:        `{"id":"p7","name":"zsh","startupCommands":[]}`,
			status:      http.StatusCreated,
			wantBody:    `{"success":true,"data":{"id":"p7","name":"zsh","startupCommands":[]}}`,
			wantWritten: terminalview.ProfileView{ID: "p7", Name: "zsh", StartupCommands: []string{}},
		},
		{
			name:   "create rejects a malformed body",
			method: http.MethodPost,
			path:   "/v1/terminal/profiles",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:        "create failure is reported",
			fake:        fakeAccess{writeErr: errBoom},
			method:      http.MethodPost,
			path:        "/v1/terminal/profiles",
			body:        `{"name":"zsh"}`,
			status:      http.StatusInternalServerError,
			wantWritten: terminalview.ProfileView{Name: "zsh"},
		},
		{
			name:        "update takes the id from the path",
			fake:        fakeAccess{profiles: known},
			method:      http.MethodPut,
			path:        "/v1/terminal/profiles/p1",
			body:        `{"id":"other","name":"bash","startupCommands":[]}`,
			status:      http.StatusOK,
			wantBody:    `{"success":true,"data":{"id":"p1","name":"bash","startupCommands":[]}}`,
			wantWritten: terminalview.ProfileView{ID: "p1", Name: "bash", StartupCommands: []string{}},
		},
		{
			name:   "update of a missing profile is not found",
			method: http.MethodPut,
			path:   "/v1/terminal/profiles/p9",
			body:   `{"name":"bash"}`,
			status: http.StatusNotFound,
		},
		{
			name:   "update rejects a malformed body",
			fake:   fakeAccess{profiles: known},
			method: http.MethodPut,
			path:   "/v1/terminal/profiles/p1",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:        "update failure is reported",
			fake:        fakeAccess{profiles: known, writeErr: errBoom},
			method:      http.MethodPut,
			path:        "/v1/terminal/profiles/p1",
			body:        `{"name":"bash"}`,
			status:      http.StatusInternalServerError,
			wantWritten: terminalview.ProfileView{ID: "p1", Name: "bash"},
		},
		{
			name:        "delete removes the profile",
			fake:        fakeAccess{profiles: known},
			method:      http.MethodDelete,
			path:        "/v1/terminal/profiles/p1",
			status:      http.StatusNoContent,
			wantDeleted: "p1",
		},
		{
			name:   "delete of a missing profile is not found",
			method: http.MethodDelete,
			path:   "/v1/terminal/profiles/p9",
			status: http.StatusNotFound,
		},
		{
			name:        "delete failure is reported",
			fake:        fakeAccess{profiles: known, writeErr: errBoom},
			method:      http.MethodDelete,
			path:        "/v1/terminal/profiles/p1",
			status:      http.StatusInternalServerError,
			wantDeleted: "p1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := tc.fake
			rec := do(newRouter(&fake), tc.method, tc.path, tc.body)
			requireResponse(t, rec, tc.status, tc.wantBody)
			require.Equal(t, tc.wantWritten, fake.written)
			require.Equal(t, tc.wantDeleted, fake.deletedID)
		})
	}
}
