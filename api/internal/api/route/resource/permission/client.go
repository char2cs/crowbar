package permission

import (
	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/gin-gonic/gin"
)

const localClient = "local"

func clientID(
	c *gin.Context,
) string {
	paired, remote := paired.From(c.Request.Context())
	if !remote {
		return localClient
	}
	return paired.ID
}
