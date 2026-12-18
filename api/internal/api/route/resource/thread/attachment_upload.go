package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadattachment "github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func upload(
	reads read.Reads,
	attachments threadattachment.Attachments,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		source, err := readSource(c)
		if err != nil {
			response.Fail(c, err)
			return
		}
		stored, err := attachments.Upload(threadattachment.UploadRequest{
			Thread: c.Param(threadParam),
			ID:     source.id,
			Name:   source.name,
			Data:   source.data,
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, stored)
	}
}
