package terminal_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

const (
	socketPath         = "/v1/threads/t1/terminals/s1/ws"
	originHeaderName   = "Origin"
	originPlaceholder  = "%s"
	attachWaitDeadline = 5 * time.Second
)

type originCase struct {
	name       string
	origin     string
	connects   bool
	statusCode int
}

func TestSocketRefusesPlainRequests(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		exists bool
		status int
	}{
		{name: "unknown session", exists: false, status: http.StatusNotFound},
		{name: "known session without upgrade", exists: true, status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := do(newRouter(&fakeAccess{exists: tc.exists}), http.MethodGet, socketPath, "")
			require.Equal(t, tc.status, rec.Code)
		})
	}
}

func TestSocketOriginPolicy(t *testing.T) {
	t.Parallel()
	cases := []originCase{
		{name: "same origin connects", origin: "http://" + originPlaceholder, connects: true, statusCode: http.StatusSwitchingProtocols},
		{name: "foreign origin is refused", origin: "http://evil.example", connects: false, statusCode: http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dialWithOrigin(t, tc)
		})
	}
}

func dialWithOrigin(
	t *testing.T,
	tc originCase,
) {
	t.Helper()
	attached := make(chan string, 1)
	srv := httptest.NewServer(newRouter(&fakeAccess{exists: true, attached: attached}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	origin := strings.ReplaceAll(tc.origin, originPlaceholder, host)
	header := http.Header{originHeaderName: []string{origin}}
	conn, resp, err := websocket.DefaultDialer.Dial("ws://"+host+socketPath, header)
	require.NotNil(t, resp)
	t.Cleanup(func() { require.NoError(t, resp.Body.Close()) })
	require.Equal(t, tc.statusCode, resp.StatusCode)
	if !tc.connects {
		require.ErrorIs(t, err, websocket.ErrBadHandshake)
		return
	}
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	require.Equal(t, "s1", awaitAttach(t, attached))
}

func awaitAttach(
	t *testing.T,
	attached <-chan string,
) string {
	t.Helper()
	select {
	case sid := <-attached:
		return sid
	case <-time.After(attachWaitDeadline):
		t.Fatal("attach was never called")
		return ""
	}
}
