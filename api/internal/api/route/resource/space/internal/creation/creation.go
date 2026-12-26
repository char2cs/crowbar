package creation

import (
	"github.com/gin-gonic/gin"

	spacecreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
)

const pathSpaces = "/spaces"

func Register(
	guarded *gin.RouterGroup,
	creator spacecreate.Creator,
) {
	guarded.POST(pathSpaces, create(creator))
}
