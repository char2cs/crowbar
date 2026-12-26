package client

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

const msgClientNotFound = "client not found"

func revoke(
	clients Roster,
	streams Streams,
	now func() time.Time,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param("id")
		err := clients.Revoke(c.Request.Context(), id, now())
		if errors.Is(err, pairing.ErrClientNotFound) {
			response.WriteErr(c, http.StatusNotFound, msgClientNotFound)
			return
		}
		if err != nil {
			response.WriteErr(c, http.StatusInternalServerError, err.Error())
			return
		}
		streams.Disconnect(id)
		response.WriteQueryOK(c, gin.H{"revoked": true})
	}
}
