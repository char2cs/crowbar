package chunk

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadupload "github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

func appendUpload(
	reads read.Reads,
	uploads threadupload.Uploads,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		offset, err := strconv.ParseInt(c.Query("offset"), 10, 64)
		if err != nil || offset < 0 {
			response.Fail(c, ErrOffsetRequired)
			return
		}
		received, err := uploads.Append(c.Param(scope.ThreadParam), c.Param(uploadParam), offset, c.Request.Body)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, attachmentReceipt{Received: received})
	}
}
