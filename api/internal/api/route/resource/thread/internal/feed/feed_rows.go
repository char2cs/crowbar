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

const defaultPageBytes = 256 << 10

func rows(
	reads read.Read,
	feeds feed.Feed,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		before, err := queryInt(c, "before", 0)
		if err != nil {
			response.Fail(c, err)
			return
		}
		bytes, err := queryInt(c, "bytes", defaultPageBytes)
		if err != nil {
			response.Fail(c, err)
			return
		}
		page, err := feeds.Rows(c.Request.Context(), c.Param(scope.ThreadParam), before, bytes)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, feedRowsBody{
			Rows: page.Rows, From: page.From, More: page.From > 0, Earlier: page.Earlier,
		})
	}
}

func queryInt(
	c *gin.Context,
	name string,
	fallback int64,
) (
	value int64,
	err error,
) {
	raw := c.Query(name)
	if raw == "" {
		return fallback, nil
	}
	value, err = strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("query %s %q: %w", name, raw, problem.ErrInvalidArgument)
	}
	return value, nil
}
