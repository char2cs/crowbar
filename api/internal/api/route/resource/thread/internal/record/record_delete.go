package record

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadstructure "github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func remove(
	reads read.Read,
	structure threadstructure.Structure,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		taken, err := structure.Delete(c.Request.Context(), threadstructure.DeleteRequest{
			Space:     c.Param(scope.SpaceParam),
			ID:        c.Param(scope.ThreadParam),
			Operation: c.GetHeader(idempotency.Header),
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		if taken == nil {
			taken = []string{}
		}
		response.WriteQueryOK(c, map[string][]string{"takenChatIds": taken})
	}
}
