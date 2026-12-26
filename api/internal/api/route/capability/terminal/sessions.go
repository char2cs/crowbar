package terminal

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminalreaper "github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
)

const sessionIDParam = "sessionId"

func listSessions(s scope) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.WriteQueryOK(c, s.list(paramID(c), time.Now().UTC()))
	}
}

func createSession(s scope) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCreate(c)
		if !ok {
			return
		}
		sid, err := s.create(c.Request.Context(), paramID(c), req.ProfileID)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, gin.H{"sessionId": sid})
	}
}

func killSession(reaper terminalreaper.Reaper) gin.HandlerFunc {
	return func(c *gin.Context) {
		sid := c.Param(sessionIDParam)
		if err := reaper.Kill(c.Request.Context(), sid); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, sid)
	}
}
