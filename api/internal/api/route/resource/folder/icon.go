package folder

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
)

func serveIcon(
	reader reading.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		image, err := reader.Icon(c.Request.Context(), c.Param(spaceParam), c.Param(folderParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		icon.Respond(c, image)
	}
}
