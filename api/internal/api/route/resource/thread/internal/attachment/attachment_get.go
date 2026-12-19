package attachment

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/response/untrusted"
	domainattachment "github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const headerCacheControl = "Cache-Control"

func attachment(
	reads read.Reads,
	attachments domainattachment.Attachments,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		data, contentType, err := attachments.Get(c.Param(scope.ThreadParam), c.Param(fileParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		c.Header(headerCacheControl, "no-cache")
		untrusted.Write(c, contentType, data)
	}
}
