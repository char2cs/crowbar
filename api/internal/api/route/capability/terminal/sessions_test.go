package terminal_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type sessionCase struct {
	name        string
	fake        fakeAccess
	method      string
	path        string
	body        string
	status      int
	wantBody    string
	wantOwner   string
	wantProfile string
	wantKilled  string
}

func TestSessionCommands(t *testing.T) {
	t.Parallel()
	cases := []sessionCase{
		{
			name:        "create passes the profile to the thread launcher",
			fake:        fakeAccess{created: "s9"},
			method:      http.MethodPost,
			path:        "/v1/threads/t1/terminals",
			body:        `{"profileId":"p1"}`,
			status:      http.StatusCreated,
			wantBody:    `{"success":true,"data":{"sessionId":"s9"}}`,
			wantOwner:   "t1",
			wantProfile: "p1",
		},
		{
			name:      "create failure is reported",
			fake:      fakeAccess{createErr: errBoom},
			method:    http.MethodPost,
			path:      "/v1/threads/t1/terminals",
			status:    http.StatusInternalServerError,
			wantOwner: "t1",
		},
		{
			name:      "create in a space uses the space launcher",
			fake:      fakeAccess{created: "s9"},
			method:    http.MethodPost,
			path:      "/v1/spaces/sp1/terminals",
			status:    http.StatusCreated,
			wantBody:  `{"success":true,"data":{"sessionId":"s9"}}`,
			wantOwner: "sp1",
		},
		{
			name:       "kill returns the session id",
			fake:       fakeAccess{},
			method:     http.MethodDelete,
			path:       "/v1/threads/t1/terminals/s1",
			status:     http.StatusOK,
			wantBody:   `{"success":true,"data":{"id":"s1"}}`,
			wantKilled: "s1",
		},
		{
			name:       "kill failure is reported",
			fake:       fakeAccess{killErr: errBoom},
			method:     http.MethodDelete,
			path:       "/v1/spaces/sp1/terminals/s1",
			status:     http.StatusInternalServerError,
			wantKilled: "s1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := tc.fake
			rec := do(newRouter(&fake), tc.method, tc.path, tc.body)
			assertSessionCommand(t, tc, &fake, rec)
		})
	}
}

func assertSessionCommand(
	t *testing.T,
	tc sessionCase,
	fake *fakeAccess,
	rec *httptest.ResponseRecorder,
) {
	t.Helper()
	require.Equal(t, tc.status, rec.Code, rec.Body.String())
	require.Equal(t, tc.wantOwner, fake.owner)
	require.Equal(t, tc.wantProfile, fake.profileID)
	require.Equal(t, tc.wantKilled, fake.killedID)
	if tc.wantBody != "" {
		require.JSONEq(t, tc.wantBody, rec.Body.String())
	}
}
