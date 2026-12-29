package runner

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

const (
	tokenHeader = "X-Crowbar-Runner-Token"
	providerKey = "provider"
	eventKey    = "event"
)

const (
	tokenRefusedMessage = "invalid runner token"
	runnerParam         = "segid"
	jsonContentType     = "application/json"
)

func serveHook(
	hooks Hooks,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader(tokenHeader)
		if token == "" {
			response.WriteErr(c, http.StatusUnauthorized, tokenRefusedMessage)
			return
		}
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		reply, err := hooks.Handle(c.Request.Context(), hookview.Request{
			Token:    token,
			RunnerID: c.Param(runnerParam),
			Provider: c.Param(providerKey),
			Event:    c.Param(eventKey),
			Body:     raw,
		})
		if err != nil {
			response.FailLive(c, err)
			return
		}
		answerHook(c, reply)
	}
}

func answerHook(
	c *gin.Context,
	reply hookview.ReplyView,
) {
	if len(reply.Body) > 0 {
		c.Data(http.StatusOK, jsonContentType, reply.Body)
		return
	}
	if reply.Held != nil {
		holdForAnswer(c, reply.Held)
		return
	}
	c.Status(http.StatusOK)
}

func holdForAnswer(
	c *gin.Context,
	held hookview.Waiter,
) {
	stdout, err := held.Await(c.Request.Context())
	if err != nil {
		response.FailLive(c, err)
		return
	}
	if len(stdout) == 0 {
		c.Status(http.StatusOK)
		return
	}
	c.Data(http.StatusOK, jsonContentType, stdout)
}
