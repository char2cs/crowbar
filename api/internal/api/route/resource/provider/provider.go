package provider

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
)

const (
	pathProviders       = "/providers"
	pathDescriptors     = "/providers/descriptors"
	pathPermissionLevel = "/providers/permission-level"
	pathManifestFetch   = "/providers/model-manifest-fetch"
)

func Register(
	guarded *gin.RouterGroup,
	providers usecase.Usecase,
) {
	guarded.GET(pathProviders, list(providers.Catalog))
	guarded.PUT(pathProviders, replace(providers.Selection))
	guarded.GET(pathDescriptors, reports(providers.Descriptors))
	guarded.POST(pathDescriptors, upload(providers.Descriptors))
	guarded.GET(pathPermissionLevel, getLevel(providers.Selection))
	guarded.PUT(pathPermissionLevel, putLevel(providers.Selection))
	guarded.GET(pathManifestFetch, getManifest(providers.Manifest))
	guarded.PUT(pathManifestFetch, putManifest(providers.Manifest))
}
