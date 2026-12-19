package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadupload "github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

func completeUpload(
	reads read.Reads,
	uploads threadupload.Uploads,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		var body struct {
			FileName string `json:"fileName" binding:"required"`
			Size     int64  `json:"size"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Fail(c, ErrCompleteBodyInvalid)
			return
		}
		stored, err := uploads.Complete(c.Param(threadParam), c.Param(uploadParam), body.FileName, body.Size)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, stored)
	}
}
