package extension

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
)

const (
	pathExtensions    = "/extensions"
	pathContributions = "/extensions/contributions"
	pathExtension     = "/extensions/:id"
	pathEnable        = "/extensions/:id/enable"
	pathDisable       = "/extensions/:id/disable"
	pathRestart       = "/extensions/:id/restart"
	idParam           = "id"
)

func Register(
	guarded *gin.RouterGroup,
	installs usecase.Installs,
	power usecase.Power,
	reader usecase.Reader,
) {
	guarded.GET(pathExtensions, list(installs, reader))
	guarded.POST(pathExtensions, install(installs))
	guarded.GET(pathContributions, contributions(reader))
	guarded.DELETE(pathExtension, uninstall(installs))
	guarded.POST(pathEnable, enable(power))
	guarded.POST(pathDisable, disable(power))
	guarded.POST(pathRestart, restart(power))
}
