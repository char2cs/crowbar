package write

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	creator usecase.Creator,
	editor usecase.Editor,
) {
	guarded.POST(pathSpaces, create(creator))
	guarded.PATCH(pathSpace, patch(editor))
}
