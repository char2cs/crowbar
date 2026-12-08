package conform

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const permissionEvent = "permission"

func lifecycleEvents() []string {
	return []string{"session_start", "user_prompt", "turn_stop"}
}

func lifecycleRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	for _, name := range lifecycleEvents() {
		findings = append(findings, lifecycleEventFindings(doc, descriptor, name)...)
	}
	if _, declared := descriptor.Events[permissionEvent]; !declared {
		findings = append(findings, doc.warningAt("events.permission_missing", "events",
			"no permission event: the CLI's permission asks never reach the chat",
			"map the CLI's permission ask under events.permission"))
	}
	return findings
}

func lifecycleEventFindings(
	doc document,
	descriptor *spec.Descriptor,
	name string,
) (findings []Finding) {
	event, declared := descriptor.Events[name]
	if !declared {
		return []Finding{doc.errorAt("events.lifecycle_missing", "events",
			fmt.Sprintf("no %s event: a chat's turns would never open, close or resume", name),
			fmt.Sprintf("map the CLI's own %s signal under events.%s", name, name))}
	}
	for _, surface := range slices.Sorted(maps.Keys(descriptor.Surfaces)) {
		channel := descriptor.Surfaces[surface].Channel
		if receivable(event, channel) {
			continue
		}
		findings = append(findings, doc.errorAt("events.channel_missing", "events."+name,
			fmt.Sprintf("the %s surface runs over %s, but %s declares no %s block", surface, channel, name, channel),
			fmt.Sprintf("add events.%s.%s", name, channel)))
	}
	return findings
}

func receivable(
	event spec.EventSpec,
	channel spec.Channel,
) bool {
	if event.API == nil && event.Hooks == nil {
		return true
	}
	switch channel {
	case spec.ChannelAPI:
		return event.API != nil
	case spec.ChannelHooks:
		return event.Hooks != nil
	}
	return false
}
