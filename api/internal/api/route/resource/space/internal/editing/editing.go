package editing

import (
	"github.com/gin-gonic/gin"

	spaceediting "github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
)

const (
	pathSpace = "/spaces/:id"
	idParam   = "id"
)

func Register(
	guarded *gin.RouterGroup,
	editor spaceediting.Editor,
) {
	guarded.PATCH(pathSpace, patch(editor))
}
