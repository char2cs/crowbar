package lifecycle

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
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
		if !scope.InSpace(c, reads) {
			return
		}
		if err := retries.Retry(c.Request.Context(), c.Param(scope.ThreadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusAccepted, c.Param(scope.ThreadParam))
	}
}
