package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/response/untrusted"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const headerCacheControl = "Cache-Control"

func attachment(
	reads usecase.Reads,
	attachments usecase.Attachments,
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
		untrusted.Write(c, contentType, data)
	}
}
