package provider

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider/internal/descriptor"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider/internal/manifest"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
)

const (
	pathProviders = "/providers"
)

func Register(
	guarded *gin.RouterGroup,
	providers usecase.Usecase,
) {
	guarded.GET(pathProviders, list(providers.Catalog))
	guarded.PUT(pathProviders, replace(providers.Selection))
	descriptor.Register(guarded, providers.Descriptors)
	level.Register(guarded, providers.Selection)
	manifest.Register(guarded, providers.Manifest)
}
