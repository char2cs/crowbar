package navigation

import (
	"context"
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

const (
	completionPath    = "/completion"
	hoverPath         = "/hover"
	signatureHelpPath = "/signatureHelp"
)

func MountAssistant(
	rg *gin.RouterGroup,
	assistant assistance.Assistant,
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
		pos span.Position,
	) (json.RawMessage, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Position](c)
		if !ok {
			return
		}
		raw, err := call(c.Request.Context(), request.ThreadID(c), req.Path, req.Position)
		request.Raw(c, raw, err)
	}
}
