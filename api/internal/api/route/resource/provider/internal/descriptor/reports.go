package descriptor

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
)

func reports(
	descriptors descriptor.Descriptors,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		found, err := descriptors.Descriptors(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, found)
	}
}
