package search

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const searchFailedMsg = "search failed"

func failSearch(
	c *gin.Context,
	err error,
) {
	if problem.CodeOf(err) != problem.Internal {
		response.Fail(c, err)
		return
	}
	response.NoteError(c, err)
	c.JSON(http.StatusInternalServerError, response.Envelope{Success: false, Error: searchFailedMsg, Code: problem.Internal})
}
