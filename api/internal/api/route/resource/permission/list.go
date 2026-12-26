package permission

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
)

func list(
	approvals usecase.Approvals,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		views, err := approvals.List(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, views)
	}
}
