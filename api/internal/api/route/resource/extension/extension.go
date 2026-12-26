package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/extension/internal/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	domaininstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	domainpower "github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

const (
	pathExtensions    = "/extensions"
	pathContributions = "/extensions/contributions"
	pathEnable        = "/extensions/:id/enable"
	pathDisable       = "/extensions/:id/disable"
	pathRestart       = "/extensions/:id/restart"
	idParam           = "id"
)

func Register(
	guarded *gin.RouterGroup,
	installs domaininstall.Installs,
	power domainpower.Power,
	reader contribution.Reader,
) {
	guarded.GET(pathExtensions, list(installs, reader))
	guarded.GET(pathContributions, contributions(reader))
	installation.Register(guarded, installs)
	guarded.POST(pathEnable, enable(power))
	guarded.POST(pathDisable, disable(power))
	guarded.POST(pathRestart, restart(power))
}
