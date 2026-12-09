package mapping

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	ErrUnsupportedFormat = errors.New("agents: unsupported hook format")

	ErrUndeclaredEvent = errors.New("agents: undeclared hook event")
)

type Inbound struct {
	descriptor *descriptor.Descriptor
	origin     port.PromptOrigin
}

func NewInbound(
	d *descriptor.Descriptor,
	origin port.PromptOrigin,
) Inbound {
	return Inbound{descriptor: d, origin: origin}
}

func (i Inbound) Parse(
	canonical string,
	raw []byte,
	channel descriptor.Channel,
) (
	event model.CanonicalEvent,
	err error,
) {
	decoded, err := decodeHook(i.descriptor, raw, channel)
	if err != nil {
		return model.CanonicalEvent{}, err
	}
	fields, err := i.admit(canonical, channel, decoded)
	if err != nil {
		return model.CanonicalEvent{}, err
	}
	event = buildEvent(i.descriptor, canonical, fields, decoded)
	if canonical == descriptor.HookUserPrompt {
		event = i.endedShell(i.handedBack(event))
	}
	return event, nil
}

func (i Inbound) admit(
	canonical string,
	channel descriptor.Channel,
	decoded map[string]any,
) (
	fields descriptor.FieldMap,
	err error,
) {
	d := i.descriptor
	if field, owned := foreignField(d, channel, decoded); !owned {
		return nil, &ForeignConversationError{Field: field}
	}
	fields, declared := d.EventFieldsFor(canonical, channel)
	if !declared {
		return nil, fmt.Errorf(
			"%w: %q on %q (channel %q)",
			ErrUndeclaredEvent,
			canonical,
			d.ID,
			channel,
		)
	}
	when := d.EventWhenFor(canonical, channel)
	if len(when) > 0 && !Match(decoded, when) {
		return nil, &VariantMismatchError{
			Descriptor: d.ID,
			Event:      canonical,
			Channel:    string(channel),
			When:       when,
		}
	}
	return fields, checkRequired(d, canonical, channel, fields, decoded)
}

func foreignField(
	d *descriptor.Descriptor,
	channel descriptor.Channel,
	decoded map[string]any,
) (
	field string,
	owned bool,
) {
	if channel == descriptor.ChannelAPI {
		return "", true
	}
	return ownsConversation(d, decoded)
}

func buildEvent(
	d *descriptor.Descriptor,
	canonical string,
	fields descriptor.FieldMap,
	decoded map[string]any,
) (event model.CanonicalEvent) {
	tool := inboundToolSpecs{
		status:     d.EventStatusMap(canonical),
		kinds:      d.EventKindMap(canonical),
		shellKinds: d.EventShellKindMap(canonical),
		locations:  d.EventLocations(canonical),
		diffFiles:  d.EventDiffFiles(canonical),
		patch:      d.EventPatch(canonical),
	}
	event = build(
		canonical,
		fields,
		d.EventSteps(canonical),
		tool,
		decoded,
	)
	event.Tasks = buildTaskReport(d.EventRunningTasks(canonical), decoded)
	if event.Choice == nil || event.Choice.Kind != model.ChoiceToolPermission {
		return event
	}
	suggestions := EventSuggestions(d, canonical, decoded)
	event.Choice.Options = append(
		event.Choice.Options,
		suggestionOptions(fields, suggestions)...,
	)
	markReasons(event.Choice.Options, d, canonical)
	return event
}
