//go:build testhooks

package hook

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func serveFrames(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/v1/stream" {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	upgrader := websocket.Upgrader{}
	stream, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = stream.Close() }()
	for _, frame := range []string{"ready", "synced"} {
		if stream.WriteMessage(websocket.TextMessage, []byte(frame)) != nil {
			return
		}
	}
	_, _, _ = stream.ReadMessage()
}

func streamingSocket(
	t *testing.T,
) string {
	t.Helper()
	socket := testutil.ShortSocket(t)
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := &http.Server{Handler: http.HandlerFunc(serveFrames), ReadHeaderTimeout: 30 * time.Second}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	return socket
}

func framesFrom(
	t *testing.T,
	socket string,
) (
	frames []string,
) {
	t.Helper()
	client := websocket.Dialer{NetDialContext: func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}
	stream, response, err := client.DialContext(t.Context(), "ws://crowbar.local/v1/stream", nil)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	defer func() { require.NoError(t, stream.Close()) }()
	for range 2 {
		_, frame, err := stream.ReadMessage()
		if err != nil {
			break
		}
		frames = append(frames, string(frame))
	}
	return frames
}

func TestAnnounceReady_DropsTheStreamAfterItsFirstFrameAsOftenAsAsked(
	t *testing.T,
) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	t.Setenv("CROWBAR_TESTHOOKS_LOST_STREAMS", "2")
	socket := streamingSocket(t)
	require.NoError(t, New().AnnounceReady(t.Context(), io.Discard, "unix://"+socket))

	assert.Equal(t, []string{"ready", "synced"}, framesFrom(t, socket+".hooks"), "the hooks socket is spared")
	assert.Equal(t, []string{"ready"}, framesFrom(t, socket), "first drop")
	assert.Equal(t, []string{"ready"}, framesFrom(t, socket), "second drop")
	assert.Equal(t, []string{"ready", "synced"}, framesFrom(t, socket), "recovered")

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://crowbar.local/v1/spaces", http.NoBody)
	require.NoError(t, err)
	response, err := testutil.UnixClient(t, socket).Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusAccepted, response.StatusCode, "other routes pass")
}

func TestAnnounceReady_RefusesAnOutageItCannotServe(
	t *testing.T,
) {
	tests := []struct {
		name    string
		asked   string
		wantErr error
	}{
		{name: "not a number", asked: "nonsense", wantErr: ErrBadOutage},
		{name: "never drops", asked: "0", wantErr: ErrBadOutage},
		{name: "no daemon socket", asked: "1", wantErr: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CROWBAR_TESTHOOKS_LOST_STREAMS", tt.asked)
			err := New().AnnounceReady(t.Context(), io.Discard, "unix://"+testutil.ShortSocket(t))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
