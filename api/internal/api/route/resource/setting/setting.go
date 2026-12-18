package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/setting/internal/write"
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
	write.Register(guarded, reader, writer)
}
