package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func retry(
	reads usecase.Reads,
	retries usecase.Retries,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		if err := retries.Retry(c.Request.Context(), c.Param(threadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusAccepted, c.Param(threadParam))
	}
}
