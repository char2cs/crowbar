package run

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
)

func switchProvider(
	reads read.Reads,
	sessions session.Sessions,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var in struct {
			Provider string `json:"provider"`
			Surface  string `json:"surface"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		runnerID, err := sessions.Switch(c.Request.Context(), session.SwitchRequest{
			Thread:   c.Param(scope.ThreadParam),
			Provider: in.Provider,
			Surface:  in.Surface,
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, runnerID)
	}
}
