package placement

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
)

func place(
	reads read.Read,
	moves structure.Structure,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var in struct {
			Parent    string   `json:"parentId"`
			Index     int      `json:"index"`
			RequestID string   `json:"requestId"`
			Following []string `json:"following"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		id := c.Param(scope.ThreadParam)
		req := structure.MoveRequest{
			Space:     c.Param(scope.SpaceParam),
			ID:        id,
			Parent:    in.Parent,
			Index:     in.Index,
			RequestID: in.RequestID,
			Following: in.Following,
		}
		if err := moves.Move(c.Request.Context(), req); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}
