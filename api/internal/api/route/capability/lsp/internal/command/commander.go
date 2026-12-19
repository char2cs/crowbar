package command

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	executeCommandPath = "/executeCommand"
	formattingPath     = "/formatting"
)

func MountCommander(
	rg *gin.RouterGroup,
	commander lspaccess.Commander,
) {
	rg.POST(executeCommandPath, executeCommand(commander))
	rg.POST(formattingPath, formatting(commander))
}

func executeCommand(commander lspaccess.Commander) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[executeCommandRequest](c)
		if !ok {
			return
		}
		result, err := commander.ExecuteCommand(c.Request.Context(), request.ThreadID(c), req.Path, req.Command, req.Arguments)
		request.Value(c, result, err)
	}
}

func formatting(commander lspaccess.Commander) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[formattingRequest](c)
		if !ok {
			return
		}
		raw, err := commander.Formatting(c.Request.Context(), request.ThreadID(c), req.Path, req.Options)
		request.Raw(c, raw, err)
	}
}
