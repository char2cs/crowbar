package icon

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
	domainicon "github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
)

const (
	spaceParam = "id"
	pathIcon   = "/spaces/:id/icon"
	pathEmoji  = "/spaces/:id/icon/emoji"
)

func Register(
	guarded *gin.RouterGroup,
	reader reading.Reader,
	icons domainicon.Icons,
	pictures picture.Pictures,
) {
	guarded.GET(pathIcon, serveIcon(reader, pictures))
	guarded.PUT(pathIcon, putIcon(reader, icons, pictures))
	guarded.DELETE(pathIcon, deleteIcon(reader, icons, pictures))
	guarded.PUT(pathEmoji, putEmoji(reader, icons, pictures))
}

func serveIcon(
	reader reading.Reader,
	pictures picture.Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(spaceParam)
		found, err := reader.Get(c.Request.Context(), id)
		if err != nil || !found.Icon.HasImage {
			c.Status(http.StatusNotFound)
			return
		}
		pictures.Files.Serve(c, pictures.PathOf(id))
	}
}
