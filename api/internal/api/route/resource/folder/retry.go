package folder

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

func retry(
	operations Retrier,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(folderParam)
		if err := operations.Retry(c.Request.Context(), c.Param(spaceParam), id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}
