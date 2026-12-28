package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

func NewChoices(
	prefs choice.Preferences,
	catalog choice.Catalog,
	descriptors Descriptors,
	tools ToolSwitch,
) Choices {
	return choice.NewResolver(prefs, catalog, descriptors.Blocked, descriptors.Require, tools.MCPEnabled)
}

func NewDescriptors(
	descriptors descriptor.Registry,
) Descriptors {
	return registry.NewDescriptors(descriptors)
}

func NewLevel(
	store record.Store[setting.PermissionDefault, string],
) Level {
	return level.New(store)
}

func NewOffers(
	list func(ctx context.Context, accept func(raw []byte) bool) ([]*descriptor.Descriptor, error),
	models offer.ModelInventory,
	efforts offer.EffortInventory,
	bin env.BinPath,
	custom func(id string) bool,
) Offers {
	return offer.NewSource(list, models, efforts, bin, custom)
}

func NewToolSwitch(
	prefs record.Store[agent.ProviderPreference, string],
) ToolSwitch {
	return toolswitch.NewSwitch(prefs)
}
