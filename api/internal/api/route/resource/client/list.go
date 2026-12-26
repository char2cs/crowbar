package client

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

func list(
	clients Roster,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		out, err := clients.List(c.Request.Context())
		if err != nil {
			response.WriteErr(c, http.StatusInternalServerError, err.Error())
			return
		}
		response.WriteQueryOK(c, out)
	}
}
