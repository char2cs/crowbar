package provider

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func NewChoices(
	prefs Preferences,
	catalog Catalog,
	gate Gate,
	tools *ToolSwitch,
) *Choices {
	return choice.NewResolver(prefs, catalog, gate, tools)
}

func NewDescriptors(
	descriptors *descriptor.Registry,
) *Descriptors {
	return registry.NewDescriptors(descriptors)
}

func NewLevel(
	store port.Store[permission.Default, string],
) *Level {
	return level.New(store)
}

func NewOffers(
	descriptors Listing,
	models ModelInventory,
	efforts EffortInventory,
	bin port.BinPath,
) *Offers {
	return offer.NewSource(descriptors, models, efforts, bin)
}

func NewToolSwitch(
	prefs port.Store[agent.ProviderPreference, string],
) *ToolSwitch {
	return toolswitch.NewSwitch(prefs)
}
