package browser_test

import (
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type frameCase struct {
	name      string
	kind      int
	frame     string
	delivered bool
}

func TestRunPeer_ForwardsTextFramesAndClosesTheSessionOnDisconnect(t *testing.T) {
	cases := []frameCase{
		{name: "text frame reaches the session", kind: websocket.TextMessage, frame: `{"type":"tabs"}`, delivered: true},
		{name: "binary frame is ignored", kind: websocket.BinaryMessage, frame: "blob", delivered: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkFrames(t, tc)
		})
	}
}

func checkFrames(
	t *testing.T,
	tc frameCase,
) {
	t.Helper()
	access := newFakeAccess()
	srv := newServer(t, access)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL(srv), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	readHello(t, conn)
	session := awaitSession(t, access)

	require.NoError(t, conn.WriteMessage(tc.kind, []byte(tc.frame)))
	require.NoError(t, conn.WriteMessage(websocket.TextMessage, []byte("sentinel")))
	if tc.delivered {
		require.Equal(t, tc.frame, string(<-session.received))
	}
	require.Equal(t, "sentinel", string(<-session.received))

	require.NoError(t, conn.Close())
	awaitClosed(t, session)
}
