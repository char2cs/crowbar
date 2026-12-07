package setting

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
)

const (
	pathSettings = "/settings"
	pathSetting  = "/settings/:key"
	spaceQuery   = "space"
	keyParam     = "key"
)

func Register(
	guarded *gin.RouterGroup,
	reader usecase.Reader,
	writer usecase.Writer,
) {
	guarded.GET(pathSettings, list(reader))
	guarded.GET(pathSetting, get(reader))
	guarded.PUT(pathSetting, put(reader, writer))
	guarded.DELETE(pathSetting, reset(reader, writer))
}
