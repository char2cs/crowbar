package setting

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/setting/internal/write"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	domainwrite "github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
)

const (
	pathSettings = "/settings"
	pathSetting  = "/settings/:key"
	spaceQuery   = "space"
	keyParam     = "key"
)

func Register(
	guarded *gin.RouterGroup,
	reader reading.Reader,
	writer domainwrite.Writer,
) {
	guarded.GET(pathSettings, list(reader))
	guarded.GET(pathSetting, get(reader))
	write.Register(guarded, reader, writer)
}
