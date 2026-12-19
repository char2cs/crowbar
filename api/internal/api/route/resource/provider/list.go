package provider

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	providercatalog "github.com/char2cs/crowbar/api/internal/app/usecase/provider/catalog"
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

func list(
	catalog providercatalog.Catalog,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		providers, err := catalog.Choices(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, viewsOf(providers))
	}
}

func viewsOf(
	providers []agent.Provider,
) (
	views []model.ProviderView,
) {
	views = make([]model.ProviderView, 0, len(providers))
	for _, p := range providers {
		views = append(views, model.ProviderViewOf(p))
	}
	return views
}
