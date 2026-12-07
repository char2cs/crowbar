package hello

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

func RejectLegacy(
	c *gin.Context,
) {
	response.WriteUpgradeRequired(c)
}
