package feed

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/response/untrusted"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

const blobContentType = "text/plain; charset=utf-8"

func blob(
	reads read.Reads,
	artifacts artifact.Artifacts,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		data, err := artifacts.Blob(c.Request.Context(), c.Param(scope.ThreadParam), c.Param(refParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		untrusted.Write(c, blobContentType, data)
	}
}
