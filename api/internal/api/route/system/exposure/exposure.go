package exposure

import "github.com/gin-gonic/gin"

const pathAccess = "/access"

func Register(
	guarded *gin.RouterGroup,
	access Access,
) {
	h := handlers{access: access}
	guarded.GET(pathAccess, h.get)
	guarded.PUT(pathAccess, h.put)
}
