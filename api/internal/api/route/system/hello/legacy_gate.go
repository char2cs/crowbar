package hello

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const Message = "Update Crowbar on this host"

func RejectLegacy(
	c *gin.Context,
) {
	c.JSON(
		http.StatusUpgradeRequired,
		response.Envelope{
			Success: false,
			Error:   Message,
		},
	)
}
