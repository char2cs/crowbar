package space

import (
	"net/http"

	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

func serveIcon(
	reader usecase.Reader,
	pictures Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(idParam)
		found, err := reader.Get(c.Request.Context(), id)
		if err != nil || !found.Icon.HasImage {
			c.Status(http.StatusNotFound)
			return
		}
		pictures.Files.Serve(c, pictures.pathOf(id))
	}
}
