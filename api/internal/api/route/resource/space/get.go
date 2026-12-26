package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
)

func get(
	reader reading.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		found, err := reader.Get(c.Request.Context(), c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, spaceview.ViewOf(found))
	}
}
