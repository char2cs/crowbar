package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"

type (
	BootOwners    = standing.BootOwners
	CallDirectory = standing.CallDirectory
	RecordList    = standing.RecordList
	ToolServers   = standing.ToolServers
)

func NewBootOwners(
	registry *Registry,
) *BootOwners {
	return standing.NewBootOwners(registry.standing)
}

func NewCallDirectory(
	registry *Registry,
) *CallDirectory {
	return standing.NewCallDirectory(registry.standing)
}

func NewRecordList(
	registry *Registry,
) *RecordList {
	return standing.NewRecordList(registry)
}

func NewToolServers(
	registry *Registry,
) *ToolServers {
	return standing.NewToolServers(registry, registry.declarations, registry.grants, registry.tools)
}
