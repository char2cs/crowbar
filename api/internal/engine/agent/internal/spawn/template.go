package spawn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const serversPlaceholder = "{mcp_servers}"

func Expand(
	text string,
	ctx template.Ctx,
) string {
	return ctx.Replacer().Replace(text)
}
