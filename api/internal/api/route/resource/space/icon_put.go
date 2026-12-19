package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
)

func putIcon(
	reader read.Reader,
	icons icon.Icons,
	pictures Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id := c.Param(idParam)
		if _, err := reader.Get(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		data, ok := pictures.Uploads.ReadUpload(c)
		if !ok || !pictures.Uploads.Validate(c, data) {
			return
		}
		if err := pictures.Uploads.Store(pictures.pathOf(id), data); err != nil {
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
