package terminal_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

func TestListSessionsBody(t *testing.T) {
	t.Parallel()
	running := []terminalaccess.Session{{ID: "s1", State: "running"}}
	cases := []struct {
		name   string
		path   string
		roster []terminalaccess.Session
		want   []sessionView
	}{
		{
			name:   "thread list carries the chat id",
			path:   "/v1/threads/t1/terminals",
			roster: running,
			want:   []sessionView{{ID: "s1", ChatID: "t1", Status: "running"}},
		},
		{
			name:   "space list omits the chat id",
			path:   "/v1/spaces/sp1/terminals",
			roster: running,
			want:   []sessionView{{ID: "s1", Status: "running"}},
		},
		{
			name: "empty roster is an empty list",
			path: "/v1/threads/t1/terminals",
			want: []sessionView{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := do(newRouter(&fakeAccess{roster: tc.roster}), http.MethodGet, tc.path, "")
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, tc.want, decodeSessions(t, rec.Body.String()))
		})
	}
}
