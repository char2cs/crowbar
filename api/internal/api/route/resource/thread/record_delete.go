package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	threadstructure "github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func remove(
	reads read.Reads,
	structure threadstructure.Structure,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		taken, err := structure.Delete(c.Request.Context(), c.Param(threadParam))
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
