package storm_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

func streamServer(
	t *testing.T,
	frames map[string][]string,
) client.Endpoint {
	t.Helper()
	upgrader := websocket.Upgrader{}
	listener := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var request struct {
				Scope string `json:"scope"`
			}
			if conn.ReadJSON(&request) != nil {
				return
			}
			kind := request.Scope
			if len(kind) > 5 && kind[:5] == "chat:" {
				kind = "chat:"
			}
			for _, frame := range frames[kind] {
				if conn.WriteMessage(websocket.TextMessage, []byte(frame)) != nil {
					return
				}
			}
		}
	}))
	t.Cleanup(listener.Close)
	endpoint, err := client.NewEndpoint(listener.URL)
	require.NoError(t, err)
	return endpoint
}

func TestEventsSettleCountsChangeFramesBetweenBarriers(t *testing.T) {
	endpoint := streamServer(t, map[string][]string{
		"spaces": {`{"t":"synced","scope":"spaces"}`, `{"t":"entity","kind":"project","id":"p1"}`, `{"t":"entity","kind":"presence","id":"p2"}`, `{"t":"signal","kind":"file_change"}`},
		"chat:":  {`{"t":"closed","reason":"refused"}`},
	})
	capture := filepath.Join(t.TempDir(), "events.jsonl")
	feed, err := storm.OpenEvents(context.Background(), endpoint, binding.Request{Method: "GET", Path: "/v1/stream"}, capture, []string{"spaces"})
	require.NoError(t, err)

	first, err := feed.Settle(context.Background())
	require.NoError(t, err)
	second, err := feed.Settle(context.Background())
	require.NoError(t, err)

	require.Equal(t, 2, first)
	require.Zero(t, second)
	require.NoError(t, feed.Close())
	_, statErr := os.Stat(capture)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}
