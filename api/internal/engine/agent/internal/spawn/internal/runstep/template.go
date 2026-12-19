package runstep

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const ServersPlaceholder = "{mcp_servers}"

func Expand(
	text string,
	ctx model.TemplateCtx,
) string {
	return ctx.Replacer().Replace(text)
}
