package inboundcore

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func (i *parsing) injected(
	kind string,
	prompt string,
) (
	spec descriptor.InjectedPromptSpec,
	matched bool,
) {
	spec, matched = i.origin.MatchInjectedPrompt(prompt)
	if !matched || spec.Kind != kind {
		return descriptor.InjectedPromptSpec{}, false
	}
	return spec, true
}

func (i *parsing) handedBack(event canonical.Event) canonical.Event {
	injected, matched := i.injected(
		descriptor.InjectedPromptSubagentResult,
		event.Message,
	)
	if !matched {
		return event
	}
	scope := injected.ScopeID.Find(event.Message)
	if scope == "" {
		return event
	}
	status := injected.Status.Find(event.Message)
	resultStatuses := i.descriptor.EventStatusMap(descriptor.HookSubagentResult)
	return canonical.Event{
		Kind:      descriptor.HookSubagentResult,
		SessionID: event.SessionID,
		TurnID:    event.TurnID,
		Raw:       event.Raw,
		Subagent: &subagent.Event{
			ID:     scope,
			Status: payload.Mapped(resultStatuses, status),
			Result: strings.TrimSpace(injected.Result.Find(event.Message)),
		},
	}
}

func (i *parsing) endedShell(event canonical.Event) canonical.Event {
	if event.Kind != descriptor.HookUserPrompt {
		return event
	}
	injected, matched := i.injected(
		descriptor.InjectedPromptTaskNotification,
		event.Message,
	)
	if !matched {
		return event
	}
	summary := injected.Summary.Find(event.Message)
	note := injected.Event.Find(event.Message)
	for _, ref := range namedTasks(injected, event.Message) {
		event.Shells = append(event.Shells, canonical.ShellEvent{
			ID:       ref.ID,
			Status:   payload.Mapped(injected.StatusMap, ref.Status),
			ExitCode: ref.ExitCode,
			Summary:  summary,
			Note:     note,
		})
	}
	return event
}

func namedTasks(
	injected descriptor.InjectedPromptSpec,
	prompt string,
) (refs []descriptor.TaskRef) {
	if id := injected.TaskID.Find(prompt); id != "" {
		return []descriptor.TaskRef{{ID: id, Status: injected.Status.Find(prompt)}}
	}
	for _, item := range injected.Items {
		refs = append(refs, item.FindAll(prompt)...)
	}
	return refs
}
