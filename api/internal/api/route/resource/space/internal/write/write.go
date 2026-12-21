package write

import (
	"github.com/gin-gonic/gin"

	domaincreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	creator domaincreate.Creator,
	editor editing.Editor,
) {
	guarded.POST(pathSpaces, create(creator))
	guarded.PATCH(pathSpace, patch(editor))
}
