package write

import (
	"github.com/gin-gonic/gin"

	domaincreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	creator domaincreate.Creator,
	editor edit.Editor,
) {
	guarded.POST(pathSpaces, create(creator))
	guarded.PATCH(pathSpace, patch(editor))
}
