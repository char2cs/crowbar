package icon

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	domainicon "github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
)

func putIcon(
	reader reading.Reader,
	icons domainicon.Icons,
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
		data, ok := pictures.Uploads.ReadUpload(c)
		if !ok || !pictures.Uploads.Validate(c, data) {
			return
		}
		if err := pictures.Uploads.Store(pictures.PathOf(id), data); err != nil {
			response.Fail(c, err)
			return
		}
		if _, err := icons.SetImage(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}
