package lifecycle

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const permissionEvent = "permission"

func lifecycleEvents() []string {
	return []string{"session_start", "user_prompt", "turn_stop"}
}

func Rules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	for _, name := range lifecycleEvents() {
		findings = append(findings, lifecycleEventFindings(doc, descriptor, name)...)
	}
	if _, declared := descriptor.Events[permissionEvent]; !declared {
		findings = append(findings, doc.WarningAt("events.permission_missing", "events",
			"no permission event: the CLI's permission asks never reach the chat",
			"map the CLI's permission ask under events.permission"))
	}
	return findings
}

func lifecycleEventFindings(
	doc document.YAML,
	descriptor *spec.Descriptor,
	name string,
) (findings []report.Finding) {
	declaredEvent, declared := descriptor.Events[name]
	if !declared {
		return []report.Finding{doc.ErrorAt("events.lifecycle_missing", "events",
			fmt.Sprintf("no %s event: a chat's turns would never open, close or resume", name),
			fmt.Sprintf("map the CLI's own %s signal under events.%s", name, name))}
	}
	for _, surface := range slices.Sorted(maps.Keys(descriptor.Surfaces)) {
		channel := descriptor.Surfaces[surface].Channel
		if receivable(declaredEvent, channel) {
			continue
		}
		findings = append(findings, doc.ErrorAt("events.channel_missing", "events."+name,
			fmt.Sprintf("the %s surface runs over %s, but %s declares no %s block", surface, channel, name, channel),
			fmt.Sprintf("add events.%s.%s", name, channel)))
	}
	return findings
}

func receivable(
	declaredEvent event.Spec,
	channel wire.Channel,
) bool {
	if declaredEvent.API == nil && declaredEvent.Hooks == nil {
		return true
	}
	switch channel {
	case wire.ChannelAPI:
		return declaredEvent.API != nil
	case wire.ChannelHooks:
		return declaredEvent.Hooks != nil
	}
	return false
}
