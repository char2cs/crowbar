package catalogue

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const cataloguePath = "/catalogue"

func Register(
	rg *gin.RouterGroup,
	source Source,
) {
	rg.GET(cataloguePath, serve(source))
}

func serve(
	source Source,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.WriteQueryOK(c, source.Catalogue())
	}
}
