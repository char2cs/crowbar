package write

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/read"
	domainwrite "github.com/char2cs/crowbar/api/internal/app/usecase/setting/write"
)

const (
	pathSetting = "/settings/:key"
	spaceQuery  = "space"
	keyParam    = "key"
)

func Register(
	guarded *gin.RouterGroup,
	reader read.Reader,
	writer domainwrite.Writer,
) {
	guarded.PUT(pathSetting, put(reader, writer))
	guarded.DELETE(pathSetting, reset(reader, writer))
}
