package folder

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrange"
)

func remove(
	arranger arrange.Arranger,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(folderParam)
		if err := arranger.Delete(c.Request.Context(), c.Param(spaceParam), id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}
