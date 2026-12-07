package system

import (
	"github.com/gin-gonic/gin"
)

const browseRoute = "/system/browse"

func Register(
	rg *gin.RouterGroup,
) {
	rg.GET(browseRoute, Browse)
}
