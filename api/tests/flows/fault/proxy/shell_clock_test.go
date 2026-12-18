package proxy_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/proxy"

	"github.com/stretchr/testify/require"
)

func answerOnce(
	listener net.Listener,
	reply string,
	seen chan<- map[string]any,
) {
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	var request map[string]any
	if err == nil && json.Unmarshal(line, &request) == nil {
		seen <- request
		_, err = conn.Write([]byte(reply + "\n"))
	}
	if err != nil || conn.Close() != nil {
		return
	}
}

func serveDriver(
	t *testing.T,
	reply string,
) (
	socket string,
	requests <-chan map[string]any,
) {
	t.Helper()
	dir, err := os.MkdirTemp("", "drv")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	socket = filepath.Join(dir, "driver.sock")
	var config net.ListenConfig
	listener, err := config.Listen(context.Background(), "unix", socket)
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	seen := make(chan map[string]any, 1)
	go answerOnce(listener, reply, seen)
	return socket, seen
}

func TestShellClockAdvance(t *testing.T) {
	cases := []struct {
		name    string
		reply   string
		by      time.Duration
		wantErr error
	}{
		{name: "accepted", reply: `{"id":1,"status":"ok"}`, by: 1500 * time.Millisecond},
		{name: "refused", reply: `{"id":1,"status":"error","message":"no clock"}`, by: time.Second, wantErr: proxy.ErrClockRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			socket, requests := serveDriver(t, tc.reply)

			err := proxy.NewShellClock(socket).Advance(context.Background(), tc.by)

			require.ErrorIs(t, err, tc.wantErr)
			request := <-requests
			require.Equal(t, "clock.advance", request["op"])
			require.InDelta(t, float64(tc.by.Milliseconds()), request["millis"], 0)
		})
	}
}

func TestShellClockRefusesLessThanAMillisecond(t *testing.T) {
	socket, requests := serveDriver(t, `{"id":1,"status":"ok"}`)

	err := proxy.NewShellClock(socket).Advance(context.Background(), time.Microsecond)

	require.ErrorIs(t, err, proxy.ErrAdvanceTooSmall)
	require.Empty(t, requests)
}

func TestShellClockWithoutDriver(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.sock")

	err := proxy.NewShellClock(missing).Advance(context.Background(), time.Second)

	require.Error(t, err)
}
