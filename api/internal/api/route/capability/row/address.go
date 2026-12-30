package row

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	spaceParam  = "id"
	folderParam = "fid"
)

const notInSpaceMessage = "no such row in this space"

func Address(
	rows Lookup,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderID := c.Param(folderParam)
		space, err := rows.RowSpace(c.Request.Context(), folderID)
		if err != nil {
			response.Fail(c, err)
			c.Abort()
			return
		}
		if space != c.Param(spaceParam) {
			response.WriteErr(c, http.StatusNotFound, notInSpaceMessage)
			c.Abort()
			return
		}
		rename(c.Params, spaceParam, folderID)
	}
}

func rename(
	params gin.Params,
	key string,
	value string,
) {
	for i := range params {
		if params[i].Key == key {
			params[i].Value = value
		}
	}
}
