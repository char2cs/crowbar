package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func inSpace(
	c *gin.Context,
	reads usecase.Reads,
) (
	ok bool,
) {
	record, err := reads.Get(c.Request.Context(), c.Param(threadParam))
	if err != nil {
		response.Fail(c, err)
		return false
	}
	if record.SpaceID != c.Param(spaceParam) {
		response.Fail(c, problem.ErrNotFound)
		return false
	}
	return true
}
