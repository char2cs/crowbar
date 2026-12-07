package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const UpdateHostMessage = "Update Crowbar on this host"

func WriteUpgradeRequired(
	c *gin.Context,
) {
	c.JSON(
		http.StatusUpgradeRequired,
		Envelope{
			Success: false,
			Error:   UpdateHostMessage,
		},
	)
}
