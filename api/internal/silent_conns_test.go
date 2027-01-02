package internal

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const silentDeadline = 10 * time.Second

type silentServer struct {
	conns    *silentConns
	address  string
	accepted chan struct{}
	arrived  chan struct{}
	answer   chan struct{}
}

func (s *silentServer) ServeHTTP(
	http.ResponseWriter,
	*http.Request,
) {
	close(s.arrived)
	<-s.answer
}

func newSilentServer(
	t *testing.T,
) (
	held *silentServer,
) {
	t.Helper()
	held = &silentServer{accepted: make(chan struct{}, 1), arrived: make(chan struct{}), answer: make(chan struct{})}
	server := &http.Server{ReadHeaderTimeout: silentDeadline, Handler: held}
	held.conns = watchSilent(server)
	observe := server.ConnState
	server.ConnState = func(
		conn net.Conn,
		state http.ConnState,
	) {
		observe(conn, state)
		if state == http.StateNew {
			held.accepted <- struct{}{}
		}
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	held.address = listener.Addr().String()
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	t.Cleanup(func() {
		require.NoError(t, server.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	return held
}

func (s *silentServer) dial(
	t *testing.T,
) (
	conn net.Conn,
) {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", s.address)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(silentDeadline)))
	<-s.accepted
	return conn
}

func TestSilentConns_CloseEndsWhatHasSentNothing(t *testing.T) {
	server := newSilentServer(t)
	client := server.dial(t)

	server.conns.Close()

	_, err := client.Read(make([]byte, 1))
	require.ErrorIs(t, err, io.EOF)
}

func TestSilentConns_CloseLeavesARequestInProgress(t *testing.T) {
	server := newSilentServer(t)
	client := server.dial(t)
	_, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: daemon\r\n\r\n")
	require.NoError(t, err)
	<-server.arrived

	server.conns.Close()
	close(server.answer)

	_, err = bufio.NewReader(client).ReadByte()
	require.NoError(t, err)
}

func TestSilentConns_ClosesWhatArrivesAfterClose(t *testing.T) {
	server := newSilentServer(t)
	server.conns.Close()

	_, err := server.dial(t).Read(make([]byte, 1))

	require.ErrorIs(t, err, io.EOF)
}
