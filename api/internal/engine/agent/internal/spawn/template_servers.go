package spawn

import (
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	shimSubcommand = "mcp"
	shimRelayFlag  = "--relay"
	shimServerFlag = "--server"
	shimTokenFlag  = "--token-file"
	shimHostFlag   = "--host"
)

func serverEntries(
	servers []string,
	ctx model.TemplateCtx,
) (
	entries []any,
) {
	entries = make([]any, len(servers))
	for index, name := range servers {
		entries[index] = serverEntry(name, ctx)
	}
	return entries
}

func serverEntry(
	name string,
	ctx model.TemplateCtx,
) map[string]any {
	return map[string]any{
		"name":    name,
		"command": ctx.CrowbarBin,
		"args": []any{
			shimSubcommand,
			shimRelayFlag, ctx.RelayID,
			shimServerFlag, name,
			shimTokenFlag, ctx.RelayTokenFile(),
			shimHostFlag, ctx.DaemonHost,
		},
		"env": []any{
			map[string]any{"name": home.EnvVar, "value": ctx.CrowbarHome},
		},
	}
}
