package hello

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response/upgrade"
)

func RejectLegacy(
	c *gin.Context,
) {
	upgrade.Required(c)
}
