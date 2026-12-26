package auth_test

import (
	"io"
	"net"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
)

func hijackAs(
	t *testing.T,
	conns *auth.Conns,
) (
	held net.Conn,
	peer net.Conn,
) {
	t.Helper()
	r := newRouter(pairedStore(), conns, func(c *gin.Context) {
		var err error
		held, _, err = c.Writer.Hijack()
		assert.NoError(t, err)
	})
	rec := &hijackRecorder{ResponseRecorder: httptest.NewRecorder()}
	r.ServeHTTP(rec, tlsRequest(t, "Bearer "+token))
	require.NotNil(t, rec.peer)
	t.Cleanup(func() { _ = rec.peer.Close() })
	return held, rec.peer
}

func assertClosedByPeer(
	t *testing.T,
	peer net.Conn,
) {
	t.Helper()
	_, err := peer.Read(make([]byte, 1))
	assert.ErrorIs(t, err, io.EOF)
}

func TestConns_DisconnectClosesTheClientsConnections(t *testing.T) {
	t.Parallel()
	conns := auth.NewConns()
	_, peer := hijackAs(t, conns)

	conns.Disconnect(pairedID)

	assertClosedByPeer(t, peer)
}

func TestConns_DisconnectLeavesOtherClientsOpen(t *testing.T) {
	t.Parallel()
	conns := auth.NewConns()
	held, peer := hijackAs(t, conns)

	conns.Disconnect("c2")

	require.NoError(t, held.Close())
	assertClosedByPeer(t, peer)
}

func TestConns_DisconnectAfterTheConnectionClosedIsHarmless(t *testing.T) {
	t.Parallel()
	conns := auth.NewConns()
	held, peer := hijackAs(t, conns)
	require.NoError(t, held.Close())

	conns.Disconnect(pairedID)
	conns.Disconnect(pairedID)

	assertClosedByPeer(t, peer)
}
