package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
)

func contributions(
	reader contribution.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		response.WriteQueryOK(c, reader.Contributions())
	}
}
