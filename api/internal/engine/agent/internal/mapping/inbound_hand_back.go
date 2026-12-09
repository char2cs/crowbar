package mapping

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func (i Inbound) injected(
	kind string,
	prompt string,
) (
	spec descriptor.InjectedPromptSpec,
	matched bool,
) {
	origin, matched := i.Origin.MatchInjectedPrompt(prompt)
	if !matched || origin.Kind != kind {
		return descriptor.InjectedPromptSpec{}, false
	}
	for _, declared := range i.Descriptor.InjectedPrompts {
		if declared.Kind == kind {
			return declared, true
		}
	}
	return descriptor.InjectedPromptSpec{}, false
}

func (i Inbound) handedBack(event model.CanonicalEvent) model.CanonicalEvent {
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
	resultStatuses := i.Descriptor.EventStatusMap(descriptor.HookSubagentResult)
	return model.CanonicalEvent{
		Kind:      descriptor.HookSubagentResult,
		SessionID: event.SessionID,
		TurnID:    event.TurnID,
		Raw:       event.Raw,
		Subagent: &model.SubagentEvent{
			ID:     scope,
			Status: mapped(resultStatuses, status),
			Result: strings.TrimSpace(injected.Result.Find(event.Message)),
		},
	}
}

func (i Inbound) endedShell(event model.CanonicalEvent) model.CanonicalEvent {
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
		event.Shells = append(event.Shells, model.ShellEvent{
			ID:       ref.ID,
			Status:   mapped(injected.StatusMap, ref.Status),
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
