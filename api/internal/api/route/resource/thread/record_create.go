package thread

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func create(
	creation usecase.Creation,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in struct {
			ID           string                   `json:"id"`
			Folder       string                   `json:"folder"`
			ParentThread string                   `json:"parentThreadId"`
			Provider     string                   `json:"provider"`
			Prompt       string                   `json:"prompt"`
			Surface      string                   `json:"surface"`
			Footers      []newthread.CreateFooter `json:"footers"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		created, err := creation.Create(c.Request.Context(), newthread.CreateRequest{
			ID:           in.ID,
			Space:        c.Param(spaceParam),
			Folder:       in.Folder,
			ParentThread: in.ParentThread,
			Prompt:       in.Prompt,
			Provider:     in.Provider,
			Surface:      in.Surface,
			Footer:       in.Footers,
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, viewOfRecord(created))
	}
}
