package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type providerStages struct {
	defaults *provider.Level
	gate     *provider.Descriptors
	offers   *provider.Offers
	choices  *provider.Choices
}

func newProviderStages(
	ports Ports,
	registry *descriptor.Registry,
	inventory *discovery.Inventory,
	tools *provider.ToolSwitch,
) providerStages {
	gate := provider.NewDescriptors(registry)
	offers := provider.NewOffers(registry, inventory, inventory, ports.BinPath)
	return providerStages{
		defaults: provider.NewLevel(ports.PermissionDefaults),
		gate:     gate,
		offers:   offers,
		choices:  provider.NewChoices(ports.ProviderPreferences, offers, gate, tools),
	}
}
