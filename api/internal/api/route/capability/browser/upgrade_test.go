package browser_test

import (
	"net/http"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type originCase struct {
	name    string
	origin  string
	allowed bool
}

func TestUpgrade_AdmitsOnlyLocalOrigins(t *testing.T) {
	cases := []originCase{
		{name: "no origin header", origin: "", allowed: true},
		{name: "tauri shell", origin: "tauri://localhost", allowed: true},
		{name: "localhost page", origin: "http://localhost:3000", allowed: true},
		{name: "loopback page", origin: "http://127.0.0.1:5173", allowed: true},
		{name: "foreign page", origin: "https://evil.example", allowed: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkOrigin(t, tc)
		})
	}
}

func checkOrigin(
	t *testing.T,
	tc originCase,
) {
	t.Helper()
	srv := newServer(t, newFakeAccess())
	header := http.Header{}
	if tc.origin != "" {
		header.Set("Origin", tc.origin)
	}
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL(srv), header)
	if !tc.allowed {
		require.Error(t, err)
		require.Nil(t, conn)
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
		require.NoError(t, resp.Body.Close())
		return
	}
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	readHello(t, conn)
}
