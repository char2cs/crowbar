package browser

import (
	"time"

	"github.com/gin-gonic/gin"

	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
)

func RegisterWithKeepalive(
	rg *gin.RouterGroup,
	access browseraccess.Access,
	ping time.Duration,
	pong time.Duration,
) {
	register(rg, access, keepalive{ping: ping, pong: pong})
}
