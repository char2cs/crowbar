package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func get(
	reads usecase.Reads,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		snapshot, err := reads.Snapshot(c.Request.Context(), c.Param(threadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		if snapshot.Record.SpaceID != c.Param(spaceParam) {
			response.Fail(c, problem.ErrNotFound)
			return
		}
		response.WriteQueryOK(c, viewOfSnapshot(snapshot))
	}
}
