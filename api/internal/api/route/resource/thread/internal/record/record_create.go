package record

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	threadcreation "github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
)

func create(
	creation threadcreation.Creation,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in struct {
			ID              string                        `json:"id"`
			Folder          string                        `json:"folder"`
			ParentThread    string                        `json:"parentThreadId"`
			Provider        string                        `json:"provider"`
			Model           string                        `json:"model"`
			Effort          string                        `json:"effort"`
			PermissionLevel string                        `json:"permissionLevel"`
			Prompt          string                        `json:"prompt"`
			PromptID        string                        `json:"promptId"`
			Surface         string                        `json:"surface"`
			Footers         []threadcreation.CreateFooter `json:"footers"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		created, err := creation.Create(c.Request.Context(), threadcreation.CreateRequest{
			ID:              in.ID,
			Space:           c.Param(scope.SpaceParam),
			Folder:          in.Folder,
			ParentThread:    in.ParentThread,
			Prompt:          in.Prompt,
			PromptID:        in.PromptID,
			Provider:        in.Provider,
			Model:           in.Model,
			Effort:          in.Effort,
			PermissionLevel: in.PermissionLevel,
			Surface:         in.Surface,
			Footer:          in.Footers,
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, created)
	}
}
