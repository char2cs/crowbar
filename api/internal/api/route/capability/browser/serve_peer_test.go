package browser_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/browser"
)

func TestServePeer_RefusesAClientThatCameOverTLS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	browser.Register(engine.Group("/v1"), newFakeAccess())
	srv := httptest.NewTLSServer(engine)
	t.Cleanup(srv.Close)

	transport, ok := srv.Client().Transport.(*http.Transport)
	require.True(t, ok)
	dialer := websocket.Dialer{TLSClientConfig: transport.TLSClientConfig}
	conn, resp, err := dialer.Dial("wss"+strings.TrimPrefix(srv.URL, "https")+peerURL, nil)
	require.Error(t, err)
	require.Nil(t, conn)
	require.Equal(t, http.StatusForbidden, resp.StatusCode, "paired network clients are not the desktop")
	require.NoError(t, resp.Body.Close())
}
