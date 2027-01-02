package spawnarg

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const (
	ServersValue       = "mcp_servers"
	ServersPlaceholder = "{" + ServersValue + "}"
)

func Expand(
	text string,
	ctx template.Values,
) string {
	return ctx.Replacer().Replace(text)
}
