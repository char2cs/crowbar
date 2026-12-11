package thread

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func appendUpload(
	reads usecase.Reads,
	uploads usecase.Uploads,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		offset, err := strconv.ParseInt(c.Query("offset"), 10, 64)
		if err != nil || offset < 0 {
			response.Fail(c, ErrOffsetRequired)
			return
		}
		received, err := uploads.Append(c.Param(threadParam), c.Param(uploadParam), offset, c.Request.Body)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, attachmentReceipt{Received: received})
	}
}
