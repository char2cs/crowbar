package lsp

import (
	"context"
	"encoding/json"

	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const (
	completionPath    = "/completion"
	hoverPath         = "/hover"
	signatureHelpPath = "/signatureHelp"
)

func mountAssistant(
	rg *gin.RouterGroup,
	assistant lspaccess.Assistant,
) {
	rg.POST(completionPath, positionRaw(assistant.Completion))
	rg.POST(hoverPath, positionRaw(assistant.Hover))
	rg.POST(signatureHelpPath, positionRaw(assistant.SignatureHelp))
}

func positionRaw(
	call func(
		ctx context.Context,
		threadID string,
		filePath string,
		pos domlsp.Position,
	) (json.RawMessage, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[positionRequest](c)
		if !ok {
			return
		}
		raw, err := call(c.Request.Context(), threadID(c), req.Path, req.Position)
		writeRaw(c, raw, err)
	}
}
