package lsp

import (
	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	executeCommandPath = "/executeCommand"
	formattingPath     = "/formatting"
)

func mountCommander(
	rg *gin.RouterGroup,
	commander lspaccess.Commander,
) {
	rg.POST(executeCommandPath, executeCommand(commander))
	rg.POST(formattingPath, formatting(commander))
}

func executeCommand(commander lspaccess.Commander) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[executeCommandRequest](c)
		if !ok {
			return
		}
		result, err := commander.ExecuteCommand(c.Request.Context(), threadID(c), req.Path, req.Command, req.Arguments)
		writeValue(c, result, err)
	}
}

func formatting(commander lspaccess.Commander) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[formattingRequest](c)
		if !ok {
			return
		}
		raw, err := commander.Formatting(c.Request.Context(), threadID(c), req.Path, req.Options)
		writeRaw(c, raw, err)
	}
}
