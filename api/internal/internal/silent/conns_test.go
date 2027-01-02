package silent_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/silent"
)

const awaitTimeout = 10 * time.Second

func TestConns_CloseEndsOnlyWhatHasSentNothing(t *testing.T) {
	tests := []struct {
		name   string
		sends  string
		closed bool
	}{
		{name: "nothing sent", closed: true},
		{name: "a request in progress", sends: "GET / HTTP/1.1\r\nHost: daemon\r\n\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arrived := make(chan struct{})
			answer := make(chan struct{})
			server := &http.Server{ReadHeaderTimeout: awaitTimeout, Handler: http.HandlerFunc(func(
				_ http.ResponseWriter,
				_ *http.Request,
			) {
				close(arrived)
				<-answer
			})}
			conns := silent.Watch(server)
			accepted := make(chan struct{}, 1)
			observe := server.ConnState
			server.ConnState = func(conn net.Conn, state http.ConnState) {
				observe(conn, state)
				if state == http.StateNew {
					accepted <- struct{}{}
				}
			}
			client := dial(t, serve(t, server))
			<-accepted
			_, err := io.WriteString(client, tt.sends)
			require.NoError(t, err)
			if !tt.closed {
				<-arrived
			}

			conns.Close()
			close(answer)

			_, err = bufio.NewReader(client).ReadByte()
			if tt.closed {
				require.ErrorIs(t, err, io.EOF)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestConns_ClosesWhatArrivesAfterClose(t *testing.T) {
	server := &http.Server{ReadHeaderTimeout: awaitTimeout, Handler: http.NotFoundHandler()}
	silent.Watch(server).Close()

	_, err := dial(t, serve(t, server)).Read(make([]byte, 1))

	require.ErrorIs(t, err, io.EOF)
}

func serve(
	t *testing.T,
	server *http.Server,
) (
	address string,
) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	t.Cleanup(func() {
		require.NoError(t, server.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	return listener.Addr().String()
}

func dial(
	t *testing.T,
	address string,
) net.Conn {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", address)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(awaitTimeout)))
	return conn
}
