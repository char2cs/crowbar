package browser

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
)

const tlsRefusal = "the browser peer socket is only served over the local socket"

func servePeer(
	c *gin.Context,
	access browseraccess.Access,
	alive keepalive,
) {
	if c.Request.TLS != nil {
		response.WriteErr(c, http.StatusForbidden, tlsRefusal)
		return
	}
	conn, err := upgradePeer(c)
	if err != nil {
		return
	}
	defer closePeer(c, conn)
	runPeer(conn, access, alive)
}

func closePeer(
	c *gin.Context,
	conn *websocket.Conn,
) {
	if err := conn.Close(); err != nil {
		slog.DebugContext(c.Request.Context(), "browser: close the peer socket", "err", err)
	}
}
