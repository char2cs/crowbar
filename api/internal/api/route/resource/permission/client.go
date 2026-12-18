package permission

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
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
