package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func get(
	reads read.Read,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		snapshot, err := reads.Snapshot(c.Request.Context(), c.Param(scope.ThreadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		if snapshot.Space != c.Param(scope.SpaceParam) {
			response.Fail(c, problem.ErrNotFound)
			return
		}
		response.WriteQueryOK(c, snapshot)
	}
}
