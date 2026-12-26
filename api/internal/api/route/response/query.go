package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func WriteQueryOK(
	c *gin.Context,
	data any,
) {
	WriteQueryWithStatus(
		c,
		http.StatusOK,
		data,
	)
}

func WriteQueryWithStatus(
	c *gin.Context,
	status int,
	data any,
) {
	c.JSON(
		status,
		Envelope{
			Success: true,
			Data:    data,
		},
	)
}

func WriteNoContent(
	c *gin.Context,
) {
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}
