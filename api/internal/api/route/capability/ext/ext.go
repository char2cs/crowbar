package ext

import "github.com/gin-gonic/gin"

const (
	pathAction = "/ext/:id/action"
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
	guarded.POST(pathAction, action(actions))
	guarded.GET(pathUI, serveUI(files))
	guarded.GET(pathStatus, status(statuses))
}
