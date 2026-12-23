//go:build testhooks

package outage_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/outage"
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

func daemonSocket(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "o")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	socket := filepath.Join(dir, "e.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := &http.Server{Handler: http.HandlerFunc(serveFrames), ReadHeaderTimeout: outage.HeaderTimeout}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	return socket
}

func dialer(
	socket string,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}
}

func framesFrom(
	t *testing.T,
	socket string,
	want int,
) (
	frames []string,
) {
	t.Helper()
	client := websocket.Dialer{NetDialContext: dialer(socket)}
	stream, response, err := client.DialContext(t.Context(), "ws://crowbar.local/v1/stream", nil)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	defer func() { require.NoError(t, stream.Close()) }()
	for range want {
		_, frame, err := stream.ReadMessage()
		if err != nil {
			break
		}
		frames = append(frames, string(frame))
	}
	return frames
}

func TestFront_DropsTheStreamAfterItsFirstFrameAsOftenAsAsked(
	t *testing.T,
) {
	socket := daemonSocket(t)
	t.Setenv(outage.Env, "2")
	daemon, err := outage.Front(t.Context(), socket)
	require.NoError(t, err)
	require.NotEqual(t, socket, daemon)

	assert.Equal(t, []string{"ready", "synced"}, framesFrom(t, daemon, 2), "the daemon itself is spared")
	assert.Equal(t, []string{"ready"}, framesFrom(t, socket, 2), "first drop")
	assert.Equal(t, []string{"ready"}, framesFrom(t, socket, 2), "second drop")
	assert.Equal(t, []string{"ready", "synced"}, framesFrom(t, socket, 2), "recovered")

	client := &http.Client{Transport: &http.Transport{DialContext: dialer(socket)}}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://crowbar.local/v1/spaces", http.NoBody)
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusAccepted, response.StatusCode, "other routes pass")
}

func TestFront_LeavesTheSocketAloneWithoutAnOutage(
	t *testing.T,
) {
	t.Setenv(outage.Env, "")
	daemon, err := outage.Front(t.Context(), "/nowhere.sock")
	require.NoError(t, err)
	assert.Equal(t, "/nowhere.sock", daemon)
}

func TestFront_Refusals(
	t *testing.T,
) {
	tests := []struct {
		name    string
		outage  string
		wantErr error
	}{
		{name: "not a number", outage: "nonsense", wantErr: outage.ErrBadOutage},
		{name: "never drops", outage: "0", wantErr: outage.ErrBadOutage},
		{name: "no daemon socket", outage: "1", wantErr: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(outage.Env, tt.outage)
			_, err := outage.Front(t.Context(), filepath.Join(t.TempDir(), "missing.sock"))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
