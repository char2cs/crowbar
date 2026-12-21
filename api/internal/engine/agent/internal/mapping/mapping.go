package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapexpr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func Captured(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
	bool,
) {
	return reader(doc).Captured(paths)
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
	return reader(doc).Match(when, pathExpr)
}

func NewAnswerRenderer(
	d *descriptor.Descriptor,
) AnswerRenderer {
	return answerrender.NewRenderer(d, mapexpr.Resolve, suggestionsOf(d))
}

func NewInbound(
	d *descriptor.Descriptor,
	origin inboundcore.PromptOrigin,
) Inbound {
	return inboundcore.NewCore(d, origin, mapexpr.Resolve, suggestionsOf(d))
}

func NewOutbound(
	d *descriptor.Descriptor,
) Outbound {
	return outboundmap.NewMap(d)
}

func NewOutboundRouting(
	d *descriptor.Descriptor,
) OutboundRouting {
	return outboundmap.NewRouting(d)
}

func NewTelemetryParser(
	d *descriptor.Descriptor,
) TelemetryParser {
	return telemetrymap.NewParser(d, mapexpr.Resolve)
}

func Scalar(
	doc map[string]any,
	paths descriptor.Expr,
) (
	string,
	bool,
) {
	return reader(doc).Scalar(paths)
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

func reader(doc map[string]any) payload.Payload[descriptor.Expr] {
	return payload.Payload[descriptor.Expr]{Decoded: doc, Resolve: mapexpr.Resolve}
}

func pathExpr(path string) descriptor.Expr {
	return descriptor.Paths(path)
}

func suggestionsOf(
	d *descriptor.Descriptor,
) func(
	canonical string,
	decoded map[string]any,
) []any {
	return func(
		canonical string,
		decoded map[string]any,
	) []any {
		return mapexpr.EventSuggestions(d, canonical, decoded)
	}
}
