package runner

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	tokenHeader = "X-Crowbar-Runner-Token"
	hookServer  = "crw"
	providerKey = "provider"
	eventKey    = "event"
)

func serveHook(
	hooks Hooks,
	answers Answers,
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
		reply, err := hooks.Handle(c.Request.Context(), hookaccess.Request{
			Token:    token,
			Server:   hookServer,
			RunnerID: c.Param(runnerParam),
			Provider: c.Param(providerKey),
			Event:    c.Param(eventKey),
			Body:     raw,
		})
		if err != nil {
			fail(c, err)
			return
		}
		answerHook(c, reply, answers)
	}
}

func answerHook(
	c *gin.Context,
	reply agent.HookReply,
	answers Answers,
) {
	if len(reply.Body) > 0 {
		c.Data(http.StatusOK, jsonContentType, reply.Body)
		return
	}
	if reply.Ask != "" && answers.Holds(reply.Ask) {
		holdForAnswer(c, answers, reply.Ask)
		return
	}
	c.Status(http.StatusOK)
}

func holdForAnswer(
	c *gin.Context,
	answers Answers,
	askID string,
) {
	stdout, err := answers.Await(c.Request.Context(), askID)
	if err != nil {
		fail(c, err)
		return
	}
	if len(stdout) == 0 {
		c.Status(http.StatusOK)
		return
	}
	c.Data(http.StatusOK, jsonContentType, stdout)
}
