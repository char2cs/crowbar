package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func place(
	reads usecase.Reads,
	moves usecase.Structure,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		var in struct {
			Parent    string `json:"parentId"`
			Index     int    `json:"index"`
			RequestID string `json:"requestId"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		id := c.Param(threadParam)
		req := structure.MoveThreadRequest{
			Space:     c.Param(spaceParam),
			ID:        id,
			Parent:    in.Parent,
			Index:     in.Index,
			RequestID: in.RequestID,
		}
		if err := moves.Move(c.Request.Context(), req); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}
