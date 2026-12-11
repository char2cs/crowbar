package permission

import (
	"github.com/gin-gonic/gin"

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
