package browser

import (
	"time"

	"github.com/gin-gonic/gin"

	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
)

const (
	peerPath   = "/browser/peer"
	pingPeriod = 20 * time.Second
	pongWait   = 60 * time.Second
)

func Register(
	rg *gin.RouterGroup,
	access browseraccess.Access,
) {
	register(rg, access, keepalive{ping: pingPeriod, pong: pongWait})
}

func register(
	rg *gin.RouterGroup,
	access browseraccess.Access,
	alive keepalive,
) {
	rg.GET(peerPath, func(c *gin.Context) {
		servePeer(c, access, alive)
	})
}
