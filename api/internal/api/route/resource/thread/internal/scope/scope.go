package scope

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	SpaceParam  = "id"
	ThreadParam = "threadId"

	Threads = "/spaces/:id/threads"
	Thread  = Threads + "/:threadId"
)

func InSpace(
	c *gin.Context,
	reads usecase.Reads,
) (
	ok bool,
) {
	record, err := reads.Get(c.Request.Context(), c.Param(ThreadParam))
	if err != nil {
		response.Fail(c, err)
		return false
	}
	if record.Space != c.Param(SpaceParam) {
		response.Fail(c, problem.ErrNotFound)
		return false
	}
	return true
}
