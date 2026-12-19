package chunk

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadupload "github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

func beginUpload(
	reads read.Reads,
	uploads threadupload.Uploads,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var body struct {
			ID       string `json:"id" binding:"required"`
			FileName string `json:"fileName" binding:"required"`
			Size     int64  `json:"size"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Fail(c, ErrBeginBodyInvalid)
			return
		}
		received, err := uploads.Begin(c.Param(scope.ThreadParam), body.ID, body.FileName, body.Size)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, attachmentReceipt{Received: received})
	}
}
