package permission

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
)

const (
	pathPermissions = "/permissions"
	pathPermission  = "/permissions/:id"
	idParam         = "id"
)

func Register(
	guarded *gin.RouterGroup,
	approvals usecase.Approvals,
) {
	guarded.GET(pathPermissions, list(approvals))
	guarded.POST(pathPermissions, approve(approvals))
	guarded.DELETE(pathPermission, revoke(approvals))
}

const localClient = "local"

func clientID(
	c *gin.Context,
) string {
	paired, remote := paired.From(c.Request.Context())
	if !remote {
		return localClient
	}
	return paired.ID
}
