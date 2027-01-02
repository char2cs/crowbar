package folder

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
)

func remove(
	arranger arrangement.Arranger,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(folderParam)
		in := arrangement.DeleteInput{Space: c.Param(spaceParam), ID: id, Operation: c.GetHeader(idempotency.Header)}
		if err := arranger.Delete(c.Request.Context(), in); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}
