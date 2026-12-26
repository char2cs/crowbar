package ext

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext/internal/action"
)

const (
	pathUI     = "/ext/:id/ui/*rel"
	pathStatus = "/ext/:id/status"
	idParam    = "id"
	relParam   = "rel"
)

func Register(
	guarded *gin.RouterGroup,
	files Files,
	actions Actions,
	statuses Statuses,
) {
	action.Register(guarded, actions)
	guarded.GET(pathUI, serveUI(files))
	guarded.GET(pathStatus, status(statuses))
}
