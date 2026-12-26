package provider

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"
)

type Choices = choice.Resolver

type Descriptors = registry.Descriptors

type Level = level.Store

type Offers = offer.Source

type ToolSwitch = toolswitch.Switch
