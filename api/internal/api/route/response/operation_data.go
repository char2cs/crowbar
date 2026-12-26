package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type operationData struct {
	Operation operation.Operation `json:"operation"`
}

func WriteOperation(
	c *gin.Context,
	op operation.Operation,
) {
	c.JSON(
		http.StatusAccepted,
		Envelope{
			Success: true,
			Data:    operationData{Operation: op},
		},
	)
}
