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

type Inbound = inboundcore.Inbound

type Outbound = outboundmap.Outbound

type OutboundLiterals = outboundmap.OutboundLiterals

type OutboundRouting = outboundmap.OutboundRouting

type PromptOrigin = inboundcore.PromptOrigin

type SurfaceTelemetry = telemetrymap.SurfaceTelemetry

type TelemetryParser = telemetrymap.TelemetryParser
