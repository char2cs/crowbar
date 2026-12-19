package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
	extensionpower "github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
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
	installs extensioninstall.Installs,
	power extensionpower.Power,
	reader contribution.Reader,
) {
	guarded.GET(pathExtensions, list(installs, reader))
	guarded.POST(pathExtensions, install(installs))
	guarded.GET(pathContributions, contributions(reader))
	guarded.DELETE(pathExtension, uninstall(installs))
	guarded.POST(pathEnable, enable(power))
	guarded.POST(pathDisable, disable(power))
	guarded.POST(pathRestart, restart(power))
}
