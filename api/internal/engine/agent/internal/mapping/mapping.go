package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"
)

func Captured(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
	bool,
) {
	return mapfield.Captured(doc, paths)
}

func ExpandTree(
	node any,
	values map[string]string,
	literals OutboundLiterals,
) any {
	return outboundmap.ExpandTree(node, values, literals)
}

func Field(
	row map[string]any,
	path string,
) any {
	return mapwalk.Field(row, path)
}

func Match(
	doc map[string]any,
	when map[string][]string,
) bool {
	return mapfield.Match(doc, when)
}

func NewAnswerRenderer(
	d *descriptor.Descriptor,
) AnswerRenderer {
	return answerrender.NewAnswerRenderer(d)
}

func NewInbound(
	d *descriptor.Descriptor,
	origin PromptOrigin,
) Inbound {
	return inboundcore.NewInbound(d, origin)
}

func NewOutbound(
	d *descriptor.Descriptor,
) Outbound {
	return outboundmap.NewOutbound(d)
}

func NewOutboundRouting(
	d *descriptor.Descriptor,
) OutboundRouting {
	return outboundmap.NewOutboundRouting(d)
}

func NewTelemetryParser(
	d *descriptor.Descriptor,
) TelemetryParser {
	return telemetrymap.NewTelemetryParser(d)
}

func Scalar(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
) {
	return mapfield.Scalar(doc, paths)
}

func Select(
	values []any,
	path string,
) []any {
	return mapwalk.Select(values, path)
}

func Substitute(
	template string,
	values map[string]string,
) string {
	return outboundmap.Substitute(template, values)
}

func TelemetryOnSurface(
	d *descriptor.Descriptor,
	surface string,
) bool {
	return telemetrymap.TelemetryOnSurface(d, surface)
}
