package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
)

func list(
	reader reading.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		spaces, err := reader.List(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, model.SpaceViewsOf(spaces))
	}
}
