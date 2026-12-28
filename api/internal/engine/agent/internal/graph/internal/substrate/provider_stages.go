package substrate

import (
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

type ProviderStages struct {
	Defaults provider.Level
	Gate     provider.Descriptors
	Offers   provider.Offers
	Choices  provider.Choices
}

func NewProviderStages(
	defaults record.Store[setting.PermissionDefault, string],
	preferences port.ProviderPreferences,
	bin env.BinPath,
	registry descriptor.Registry,
	inventory discovery.Inventory,
	tools provider.ToolSwitch,
) ProviderStages {
	gate := provider.NewDescriptors(registry)
	offers := provider.NewOffers(registry.List, inventory, inventory, bin, registry.Custom)
	return ProviderStages{
		Defaults: provider.NewLevel(defaults),
		Gate:     gate,
		Offers:   offers,
		Choices:  provider.NewChoices(preferences, offers, gate, tools),
	}
}
