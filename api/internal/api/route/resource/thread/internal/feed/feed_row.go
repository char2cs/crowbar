package feed

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func row(
	reads read.Reads,
	feeds feed.Feeds,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		seq, err := strconv.ParseInt(c.Param(seqParam), 10, 64)
		if err != nil {
			response.Fail(c, fmt.Errorf("row seq %q: %w", c.Param(seqParam), problem.ErrInvalidArgument))
			return
		}
		found, err := feeds.Row(c.Request.Context(), c.Param(scope.ThreadParam), seq)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, found)
	}
}
