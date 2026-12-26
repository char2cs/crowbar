package spawnarg

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const ServersPlaceholder = "{mcp_servers}"

func Expand(
	text string,
	ctx template.Values,
) string {
	return ctx.Replacer().Replace(text)
}
