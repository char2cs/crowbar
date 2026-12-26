package wire_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

type answer func(request map[string]any) (line string, reply bool)

func listen(
	t *testing.T,
	path string,
	respond answer,
) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, listener.Close()) })
	go accept(listener, respond)
}

func accept(
	listener net.Listener,
	respond answer,
) {
	for {
		socket, err := listener.Accept()
		if err != nil {
			return
		}
		go converse(socket, respond)
	}
}

func converse(
	socket net.Conn,
	respond answer,
) {
	defer func() { _ = socket.Close() }()
	scanner := bufio.NewScanner(socket)
	for scanner.Scan() {
		var request map[string]any
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			return
		}
		line, reply := respond(request)
		if !reply {
			continue
		}
		if _, err := socket.Write([]byte(line + "\n")); err != nil {
			return
		}
	}
}

func okFor(
	request map[string]any,
) (
	string,
	bool,
) {
	body, err := json.Marshal(map[string]any{"id": request["id"], "status": "ok"})
	if err != nil {
		return "", false
	}
	return string(body), true
}

func socketIn(
	t *testing.T,
) string {
	t.Helper()
	return filepath.Join(testkit.ShortDir(t), "d.sock")
}

func TestDialWaitsForTheSocketAndTheReadySignal(t *testing.T) {
	path := socketIn(t)
	ctx, cancel := context.WithTimeout(context.Background(), double.TestTimeout)
	defer cancel()
	dialed := make(chan error, 1)
	go func() {
		conn, err := wire.Dial(ctx, path, double.TestPoll)
		if err == nil {
			err = conn.Close()
		}
		dialed <- err
	}()
	listen(t, path, okFor)
	require.NoError(t, <-dialed)
}

func TestDialGivesUpWhenNothingListens(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := wire.Dial(ctx, socketIn(t), double.TestPoll)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

type callCase struct {
	name    string
	line    string
	wantErr error
	refused string
	want    string
}

func answerAfterReady(
	line string,
) answer {
	ready := true
	return func(
		request map[string]any,
	) (
		string,
		bool,
	) {
		if ready {
			ready = false
			return okFor(request)
		}
		id, ok := request["id"].(float64)
		return fmt.Sprintf(line, uint64(id)), ok
	}
}

func checkCall(
	t *testing.T,
	tc callCase,
) {
	t.Helper()
	path := socketIn(t)
	listen(t, path, answerAfterReady(tc.line))
	ctx, cancel := context.WithTimeout(context.Background(), double.TestTimeout)
	defer cancel()
	conn, err := wire.Dial(ctx, path, double.TestPoll)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	reply, err := conn.Call(ctx, "keys", map[string]any{"chord": "mod+n"})
	require.Equal(t, tc.want, reply.Value)
	if tc.wantErr != nil {
		require.ErrorIs(t, err, tc.wantErr)
		return
	}
	if tc.refused != "" {
		var refused *wire.RefusedError
		require.ErrorAs(t, err, &refused)
		require.Equal(t, tc.refused, refused.Message)
		return
	}
	require.NoError(t, err)
}

func TestCallReportsWhatTheDriverAnswers(t *testing.T) {
	tests := []callCase{
		{name: "value", line: `{"id":%d,"status":"value","value":"2"}`, want: "2"},
		{name: "refusal", line: `{"id":%d,"status":"error","message":"no chord"}`, refused: "no chord"},
		{name: "other request", line: `{"id":%d9,"status":"ok"}`, wantErr: wire.ErrMismatchedReply},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkCall(t, tc)
		})
	}
}

func silentAfterReady() answer {
	ready := true
	return func(
		request map[string]any,
	) (
		string,
		bool,
	) {
		if !ready {
			return "", false
		}
		ready = false
		return okFor(request)
	}
}

func TestCallStopsWhenItsContextEnds(t *testing.T) {
	path := socketIn(t)
	listen(t, path, silentAfterReady())
	conn, err := wire.Dial(context.Background(), path, double.TestPoll)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = conn.Call(ctx, "keys", nil)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
