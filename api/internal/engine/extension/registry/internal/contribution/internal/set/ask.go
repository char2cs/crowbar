package set

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const versionSeparator = "@"

func Ask(
	parsed manifest.Manifest,
	sources []tool.Source,
) grant.Ask {
	declared := parsed.Grants
	capabilities := check.Each(slices.Sorted(maps.Keys(declared.Process)), grant.Process)
	capabilities = append(capabilities, check.Each(declared.Net, grant.Net)...)
	capabilities = append(capabilities, flagCapabilities(declared)...)
	capabilities = append(capabilities, check.Each(parsed.Uses, useCapability)...)
	return grant.Ask{
		Capabilities: capabilities,
		Templates:    templates(declared.Process),
		Tools:        check.Each(sources, grantTool),
	}
}

func flagCapabilities(
	declared manifest.Grants,
) (
	capabilities []grant.Capability,
) {
	flags := []struct {
		asked      bool
		capability grant.Capability
	}{
		{declared.ProcessAny, grant.ProcessAny},
		{declared.NetAny, grant.NetAny},
		{declared.FS == manifest.FSRead, grant.FSRead},
		{declared.FS == manifest.FSReadWrite, grant.FSReadWrite},
		{declared.Agents == manifest.AgentsStart, grant.AgentsStart},
		{declared.Agents == manifest.AgentsBackground, grant.AgentsBackground},
		{declared.Threads == manifest.ThreadsRead, grant.ThreadsRead},
		{declared.WebReturn, grant.WebReturn},
		{declared.Use == manifest.UseAny, grant.UseAny},
		{declared.Instructions, grant.Instructions},
		{declared.MCP, grant.MCP},
		{declared.Secret, grant.Secret},
	}
	for _, flag := range flags {
		if flag.asked {
			capabilities = append(capabilities, flag.capability)
		}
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

func useCapability(
	declared manifest.Use,
) grant.Capability {
	name, _, _ := strings.Cut(declared.Iface, versionSeparator)
	return grant.Use(name)
}
