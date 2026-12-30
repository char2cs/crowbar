package inboundcore

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/choicemap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/toolmap"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type parsing struct {
	descriptor  *descriptor.Descriptor
	origin      PromptOrigin
	reader      payload.Payload[descriptor.Expr]
	suggestions func(canonical string, decoded map[string]any) []any
}

func NewCore(
	d *descriptor.Descriptor,
	origin PromptOrigin,
	resolve payload.Resolver[descriptor.Expr],
	suggestions func(canonical string, decoded map[string]any) []any,
) Core {
	reader := payload.Payload[descriptor.Expr]{Resolve: resolve}
	return &parsing{descriptor: d, origin: origin, reader: reader, suggestions: suggestions}
}

func (i *parsing) Parse(
	canonical string,
	raw []byte,
	channel descriptor.Channel,
) (
	event modelcanonical.Event,
	err error,
) {
	decoded, err := decodeHook(i.descriptor, raw, channel)
	if err != nil {
		return modelcanonical.Event{}, err
	}
	source, err := i.admit(canonical, channel, i.reader.Over(decoded))
	if err != nil {
		return modelcanonical.Event{}, err
	}
	event = i.buildEvent(canonical, source)
	declared := i.descriptor.Events[canonical]
	event.LeavesRunning = declared.LeavesRunningOn(channel)
	event.OwesTurn, event.PaysTurn = declared.OwesTurn, declared.PaysTurn
	if canonical == descriptor.HookUserPrompt {
		event = i.endedShell(i.handedBack(event))
	}
	return event, nil
}

func (i *parsing) admit(
	canonical string,
	channel descriptor.Channel,
	source payload.Payload[descriptor.Expr],
) (
	admitted payload.Payload[descriptor.Expr],
	err error,
) {
	d := i.descriptor
	if field, owned := foreignField(d, channel, source); !owned {
		return source, &inboundcheck.ForeignConversationError{Field: field}
	}
	fields, declared := d.EventFieldsFor(canonical, channel)
	if !declared {
		return source, fmt.Errorf(
			"%w: %q on %q (channel %q)",
			ErrUndeclaredEvent,
			canonical,
			d.ID,
			channel,
		)
	}
	source.Canonical = canonical
	source.Fields = fields
	when := d.EventWhenFor(canonical, channel)
	if len(when) > 0 && !source.Match(when, exprOf) {
		return source, &inboundcheck.VariantMismatchError{
			Descriptor: d.ID,
			Event:      canonical,
			Channel:    string(channel),
			When:       when,
		}
	}
	return source, inboundcheck.CheckRequired(d, canonical, channel, source)
}

func foreignField(
	d *descriptor.Descriptor,
	channel descriptor.Channel,
	source payload.Payload[descriptor.Expr],
) (
	field string,
	owned bool,
) {
	if channel == descriptor.ChannelAPI {
		return "", true
	}
	return ownsConversation(d, source)
}

func (i *parsing) buildEvent(
	canonical string,
	source payload.Payload[descriptor.Expr],
) (event modelcanonical.Event) {
	d := i.descriptor
	tool := toolmap.Specs{
		Status:     d.EventStatusMap(canonical),
		Kinds:      d.EventKindMap(canonical),
		ShellKinds: d.EventShellKindMap(canonical),
		Locations:  d.EventLocations(canonical),
		DiffFiles:  d.EventDiffFiles(canonical),
		Patch:      d.EventPatch(canonical),
	}
	event = build(
		d.EventSteps(canonical),
		tool,
		source,
	)
	event.Tasks = buildTaskReport(d.EventRunningTasks(canonical), source)
	if event.Choice == nil || event.Choice.Kind != choice.KindToolPermission {
		return event
	}
	suggestions := i.suggestions(canonical, source.Decoded)
	event.Choice.Options = append(
		event.Choice.Options,
		choicemap.SuggestionOptions(source, suggestions)...,
	)
	choicemap.MarkReasons(event.Choice.Options, d, canonical)
	return event
}
