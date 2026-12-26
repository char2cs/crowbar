package client_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const eventWindow = 200 * time.Millisecond

func streamServer(
	t *testing.T,
	frames ...string,
) *client.Paired {
	t.Helper()
	upgrader := websocket.Upgrader{}
	mux := pairingMux()
	mux.HandleFunc("/v0/stream", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _, _ = conn.ReadMessage()
		_ = conn.WriteMessage(websocket.BinaryMessage, []byte{1})
		for _, frame := range frames {
			_ = conn.WriteMessage(websocket.TextMessage, []byte(frame))
		}
		_, _, _ = conn.ReadMessage()
	})
	paired, err := client.Pair(context.Background(), serve(t, mux), redeem(goodCode))
	require.NoError(t, err)
	t.Cleanup(paired.Close)
	return paired
}

func openStream(
	t *testing.T,
	paired *client.Paired,
	capture string,
) *client.Stream {
	t.Helper()
	request := binding.Request{Method: http.MethodGet, Path: "/v0/stream"}
	stream, err := client.OpenStream(context.Background(), paired, request, capture)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stream.Close()) })
	require.NoError(t, stream.Send(map[string]string{"op": "sub"}))
	return stream
}

func TestStream_ReadUntil(t *testing.T) {
	frames := []string{`{"t":"ready"}`, `{"event":"tool.started"}`, `{"event":"turn.finished"}`}
	for _, event := range []string{"turn.finished", "ready"} {
		t.Run(event, func(t *testing.T) {
			stream := openStream(t, streamServer(t, frames...), filepath.Join(t.TempDir(), "cap.jsonl"))
			got, err := stream.ReadUntil(context.Background(), event, time.Now().Add(time.Minute))
			require.NoError(t, err)
			require.True(t, got.Is(event))
		})
	}
}

func TestStream_ReadReturnsFramesInOrder(t *testing.T) {
	stream := openStream(t, streamServer(t, `{"t":"ready"}`, `{"event":"turn.finished"}`), filepath.Join(t.TempDir(), "cap.jsonl"))
	first, err := stream.Read(context.Background(), time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.True(t, first.Is("ready"))
	second, err := stream.Read(context.Background(), time.Now().Add(time.Minute))
	require.NoError(t, err)
	require.True(t, second.Is("turn.finished"))
}

func TestStream_ReadDeadline(t *testing.T) {
	stream := openStream(t, streamServer(t), filepath.Join(t.TempDir(), "cap.jsonl"))
	_, err := stream.Read(context.Background(), time.Now().Add(eventWindow))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
}

func TestStream_ReadUntilDeadline(t *testing.T) {
	stream := openStream(t, streamServer(t, `{"t":"ready"}`), filepath.Join(t.TempDir(), "cap.jsonl"))
	_, err := stream.ReadUntil(context.Background(), "never", time.Now().Add(eventWindow))
	require.ErrorIs(t, err, client.ErrEventNotSeen)
}

func TestStream_CapturesEveryTextFrameRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cap.jsonl")
	stream := openStream(t, streamServer(t, `{"t":"ready"}`, `{"event":"turn.finished"}`), path)
	_, err := stream.ReadUntil(context.Background(), "turn.finished", time.Now().Add(time.Minute))
	require.NoError(t, err)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n")
	require.Len(t, lines, 2)
	require.JSONEq(t, `{"t":"ready"}`, lines[0])
	require.JSONEq(t, `{"event":"turn.finished"}`, lines[1])
}

func TestStream_ReadUntilStopsOnCancel(t *testing.T) {
	stream := openStream(t, streamServer(t), filepath.Join(t.TempDir(), "cap.jsonl"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := stream.ReadUntil(ctx, "never", time.Now().Add(time.Minute))
	require.ErrorIs(t, err, context.Canceled)
}

func TestOpenStream_Refused(t *testing.T) {
	paired := streamServer(t)
	request := binding.Request{Method: http.MethodGet, Path: "/v0/missing"}
	_, err := client.OpenStream(context.Background(), paired, request, filepath.Join(t.TempDir(), "cap.jsonl"))
	require.Error(t, err)
}

func TestStream_SubscribeAsksForTheScope(t *testing.T) {
	heard := make(chan string, 1)
	upgrader := websocket.Upgrader{}
	mux := pairingMux()
	mux.HandleFunc("/v0/stream", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, message, _ := conn.ReadMessage()
		heard <- string(message)
		_, _, _ = conn.ReadMessage()
	})
	paired, err := client.Pair(context.Background(), serve(t, mux), redeem(goodCode))
	require.NoError(t, err)
	t.Cleanup(paired.Close)
	request := binding.Request{Method: http.MethodGet, Path: "/v0/stream"}
	stream, err := client.OpenStream(context.Background(), paired, request, filepath.Join(t.TempDir(), "cap.jsonl"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stream.Close()) })
	require.NoError(t, stream.Subscribe("projects"))
	require.JSONEq(t, `{"op":"sub","scope":"projects"}`, <-heard)
}
