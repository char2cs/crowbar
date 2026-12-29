package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"
)

type AliasDescriptor = descriptor.Descriptor

type AliasDescriptorAtWorkSpec = descriptor.AtWorkSpec

const AliasDescriptorDeliveryRestartTUI = descriptor.DeliveryRestartTUI

const AliasDescriptorDuringCompaction = descriptor.DuringCompaction

const AliasDescriptorDuringTurn = descriptor.DuringTurn

type AliasDescriptorInjectedPromptSpec = descriptor.InjectedPromptSpec

const AliasDescriptorInputPaste = descriptor.InputPaste

type AliasDescriptorPromptTypeSpec = descriptor.PromptTypeSpec

type AnswerRenderer = answerrender.Renderer

type Inbound = inboundcore.Core

type Outbound = outboundmap.Map

type OutboundLiterals = outboundmap.Literals

type OutboundRouting = outboundmap.Routing

type SurfaceTelemetry = telemetrymap.SurfaceTelemetry

type TelemetryParser = telemetrymap.Parser
