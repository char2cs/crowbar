package provider

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	providerslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
)

const (
	pathSlashCatalog = "/slash-catalog"
	idParam          = "id"
	providerQuery    = "provider"
)

func RegisterPlaces(
	spaces *gin.RouterGroup,
	threads *gin.RouterGroup,
	slash providerslash.Slash,
) {
	spaces.GET(pathSlashCatalog, placeCatalog(slash.SpaceCatalog))
	threads.GET(pathSlashCatalog, placeCatalog(slash.CheckoutCatalog))
}

func placeCatalog(
	read func(context.Context, string, string) (providerview.SlashCatalogView, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		catalog, err := read(c.Request.Context(), c.Param(idParam), c.Query(providerQuery))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, catalog)
	}
}
