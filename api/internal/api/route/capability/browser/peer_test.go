package browser_test

import (
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type sendCase struct {
	name  string
	frame string
}

func TestPeer_SendDeliversTheFrameAsOneTextMessage(t *testing.T) {
	cases := []sendCase{
		{name: "a request frame", frame: `{"type":"request","op":"eval"}`},
		{name: "an empty object", frame: `{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkSend(t, tc)
		})
	}
}

func checkSend(
	t *testing.T,
	tc sendCase,
) {
	t.Helper()
	access := newFakeAccess()
	srv := newServer(t, access)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL(srv), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	readHello(t, conn)
	session := awaitSession(t, access)

	require.NoError(t, session.peer.Send([]byte(tc.frame)))

	kind, got, err := conn.ReadMessage()
	require.NoError(t, err)
	require.Equal(t, websocket.TextMessage, kind)
	require.Equal(t, tc.frame, string(got))
}
