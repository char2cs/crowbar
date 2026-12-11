package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func abortUpload(
	reads usecase.Reads,
	attachments usecase.Attachments,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		if err := attachments.Abort(c.Param(threadParam), c.Param(uploadParam)); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}
