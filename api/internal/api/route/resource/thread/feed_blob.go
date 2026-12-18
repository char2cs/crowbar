package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const blobContentType = "text/plain; charset=utf-8"

func blob(
	reads read.Reads,
	artifacts artifact.Artifacts,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		data, err := artifacts.Blob(c.Request.Context(), c.Param(threadParam), c.Param(refParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteUntrustedFile(c, blobContentType, data)
	}
}
