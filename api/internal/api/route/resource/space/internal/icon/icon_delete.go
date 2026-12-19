package icon

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

func deleteIcon(
	reader usecase.Reader,
	icons usecase.Icons,
	pictures picture.Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id := c.Param(spaceParam)
		if _, err := reader.Get(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		pictures.Files.Remove(ctx, pictures.PathOf(id))
		if _, err := icons.ClearIcon(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}
