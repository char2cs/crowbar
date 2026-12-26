package manifest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	providermanifest "github.com/char2cs/crowbar/api/internal/app/usecase/provider/manifest"
)

const pathManifestFetch = "/providers/model-manifest-fetch"

func Register(
	guarded *gin.RouterGroup,
	manifest providermanifest.Manifest,
) {
	guarded.GET(pathManifestFetch, getManifest(manifest))
	guarded.PUT(pathManifestFetch, putManifest(manifest))
}

func getManifest(
	manifest providermanifest.Manifest,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		enabled, err := manifest.ManifestFetch(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, manifestBody{Enabled: enabled})
	}
}

func putManifest(
	manifest providermanifest.Manifest,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in manifestBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		set := manifest.DisableManifestFetch
		if in.Enabled {
			set = manifest.EnableManifestFetch
		}
		if err := set(c.Request.Context()); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, in)
	}
}
