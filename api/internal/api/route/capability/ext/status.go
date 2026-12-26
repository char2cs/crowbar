package ext

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

type Status = extension.Status

func status(
	statuses Statuses,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id, err := extension.NewID(c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		current, err := statuses.Status(id)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, current)
	}
}
