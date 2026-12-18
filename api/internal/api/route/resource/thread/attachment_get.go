package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadattachment "github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const headerCacheControl = "Cache-Control"

func attachment(
	reads read.Reads,
	attachments threadattachment.Attachments,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		data, contentType, err := attachments.Get(c.Param(threadParam), c.Param(fileParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		c.Header(headerCacheControl, "no-cache")
		response.WriteUntrustedFile(c, contentType, data)
	}
}
