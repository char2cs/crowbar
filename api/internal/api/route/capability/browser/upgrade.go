package browser

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
)

const originHeader = "Origin"

func upgradePeer(
	c *gin.Context,
) (
	conn *websocket.Conn,
	err error,
) {
	upgrader := websocket.Upgrader{CheckOrigin: checkPeerOrigin}
	return upgrader.Upgrade(c.Writer, c.Request, nil)
}

func checkPeerOrigin(r *http.Request) bool {
	return origin.Allowed(r.Header.Get(originHeader), r.Host)
}
