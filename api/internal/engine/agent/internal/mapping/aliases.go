package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/aliasdesc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"
)

type AliasDescriptor = aliasdesc.Descriptor

const AliasDescriptorDeliveryRestartTUI = aliasdesc.AliasDescriptorDeliveryRestartTUI

const AliasDescriptorDuringCompaction = aliasdesc.AliasDescriptorDuringCompaction

const AliasDescriptorDuringTurn = aliasdesc.AliasDescriptorDuringTurn

type AliasDescriptorInjectedPromptSpec = aliasdesc.InjectedPromptSpec

const AliasDescriptorInputPaste = aliasdesc.AliasDescriptorInputPaste

type AliasDescriptorPromptTypeSpec = aliasdesc.PromptTypeSpec

type AnswerRenderer = answerrender.Renderer

type Inbound = inboundcore.Core

type Outbound = outboundmap.Map

type OutboundLiterals = outboundmap.Literals

type OutboundRouting = outboundmap.Routing

type PromptOrigin = inboundcore.PromptOrigin

type SurfaceTelemetry = telemetrymap.SurfaceTelemetry

type TelemetryParser = telemetrymap.Parser
