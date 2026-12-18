package provider

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"
)

type Catalog = choice.Catalog

type Choices = choice.Resolver

type Descriptors = registry.Descriptors

type EffortInventory = offer.EffortInventory

type Gate = registry.Gate

type Level = level.Store

type Listing = registry.Listing

type ModelInventory = offer.ModelInventory

type Offers = offer.Source

type Preferences = choice.Preferences

type ToolSwitch = toolswitch.Switch
