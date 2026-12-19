package write

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
)

const (
	pathSetting = "/settings/:key"
	spaceQuery  = "space"
	keyParam    = "key"
)

func Register(
	guarded *gin.RouterGroup,
	reader usecase.Reader,
	writer usecase.Writer,
) {
	guarded.PUT(pathSetting, put(reader, writer))
	guarded.DELETE(pathSetting, reset(reader, writer))
}
