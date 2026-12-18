package provider

import (
	"github.com/char2cs/crowbar/api/internal/domain"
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
	return choice.NewChoices(prefs, catalog, gate, tools)
}

func NewDescriptors(
	descriptors *descriptor.Registry,
) *Descriptors {
	return registry.NewDescriptors(descriptors)
}

func NewLevel(
	store port.Store[domain.AgentPermissionDefault, string],
) *Level {
	return level.NewLevel(store)
}

func NewOffers(
	descriptors Listing,
	models ModelInventory,
	efforts EffortInventory,
	bin port.BinPath,
) *Offers {
	return offer.NewOffers(descriptors, models, efforts, bin)
}

func NewToolSwitch(
	prefs port.Store[domain.AgentProviderPreference, string],
) *ToolSwitch {
	return toolswitch.NewToolSwitch(prefs)
}
