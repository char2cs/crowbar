package exposure

import (
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHijacked_ClosesOnlyHijackedConnections(t *testing.T) {
	hijackedServer, hijackedClient := net.Pipe()
	plainServer, plainClient := net.Pipe()
	t.Cleanup(func() { _ = plainServer.Close(); _ = plainClient.Close(); _ = hijackedClient.Close() })
	srv := &http.Server{}
	streams := &hijacked{}
	streams.watch(srv)

	srv.ConnState(hijackedServer, http.StateHijacked)
	srv.ConnState(plainServer, http.StateActive)
	require.Len(t, streams.conns, 1)
	streams.closeAll()

	_, err := hijackedClient.Read(make([]byte, 1))
	require.Error(t, err)
	assert.Empty(t, streams.conns)
}

func TestHijacked_WatchKeepsThePreviousHook(t *testing.T) {
	var states []http.ConnState
	srv := &http.Server{ConnState: func(
		_ net.Conn,
		s http.ConnState,
	) {
		states = append(states, s)
	}}
	streams := &hijacked{}
	streams.watch(srv)
	conn, peer := net.Pipe()
	t.Cleanup(func() { _ = conn.Close(); _ = peer.Close() })

	srv.ConnState(conn, http.StateHijacked)

	assert.Equal(t, []http.ConnState{http.StateHijacked}, states)
	assert.Len(t, streams.conns, 1)
}
