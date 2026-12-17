package contribution

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func ask(
	parsed manifest.Manifest,
	sources []tool.Source,
) grant.Ask {
	declared := parsed.Grants
	capabilities := each(slices.Sorted(maps.Keys(declared.Process)), grant.Process)
	capabilities = append(capabilities, each(declared.Net, grant.Net)...)
	capabilities = append(capabilities, flagCapabilities(declared)...)
	capabilities = append(capabilities, each(parsed.Uses, useCapability)...)
	return grant.Ask{
		Capabilities: capabilities,
		Templates:    templates(declared.Process),
		Tools:        each(sources, grantTool),
	}
}

func flagCapabilities(
	declared manifest.Grants,
) (
	capabilities []grant.Capability,
) {
	if declared.FS == manifest.FSRead {
		capabilities = append(capabilities, grant.FSRead)
	}
	if declared.FS == manifest.FSReadWrite {
		capabilities = append(capabilities, grant.FSReadWrite)
	}
	if declared.Agents == manifest.AgentsStart {
		capabilities = append(capabilities, grant.AgentsStart)
	}
	if declared.MCP {
		capabilities = append(capabilities, grant.MCP)
	}
	if declared.Secret {
		capabilities = append(capabilities, grant.Secret)
	}
	return capabilities
}

func templates(
	declared map[string]manifest.ProcessTemplate,
) (
	named map[string]grant.Template,
) {
	if len(declared) == 0 {
		return nil
	}
	named = make(map[string]grant.Template, len(declared))
	for name, item := range declared {
		named[name] = grant.Template{
			Program:     item.Program,
			DenyArgs:    item.DenyArgs,
			AllowConfig: item.AllowConfig,
			Env:         item.Env,
		}
	}
	return named
}

func grantTool(
	source tool.Source,
) grant.Tool {
	return grant.Tool{Name: source.Name, Description: source.Description, Schema: string(source.Schema)}
}
