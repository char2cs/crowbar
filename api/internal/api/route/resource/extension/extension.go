package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/extension/internal/install"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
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
	installs usecase.Installs,
	power usecase.Power,
	reader usecase.Reader,
) {
	guarded.GET(pathExtensions, list(installs, reader))
	guarded.GET(pathContributions, contributions(reader))
	install.Register(guarded, installs)
	guarded.POST(pathEnable, enable(power))
	guarded.POST(pathDisable, disable(power))
	guarded.POST(pathRestart, restart(power))
}
