package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const (
	stepHooks      = "hooks"
	telemetryEvent = "telemetry"
)

func hookStep(l Host) step.Outcome {
	records := l.HookRecords()
	if len(records) == 0 {
		return silentHooks(l)
	}
	names := make([]string, 0, len(records))
	for _, record := range records {
		if err := parseHook(l, record); err != nil {
			return step.Fail(stepHooks, fmt.Sprintf("%s: %v", record.Event, err))
		}
		names = append(names, record.Event)
	}
	return step.Pass(stepHooks, "delivered and parsed: "+strings.Join(dedupe(names), ", "))
}

func silentHooks(l Host) step.Outcome {
	if l.Options().Turn {
		return step.Fail(stepHooks, "no hook ever reached the relay")
	}
	return step.Skip(stepHooks, "no hook fired at boot; this provider reports on the first turn (--turn)")
}

func parseHook(
	l Host,
	record live.HookRecord,
) error {
	if record.Event == telemetryEvent {
		return l.Runtime().Hooks.ParseTelemetry(record.Payload, time.Now())
	}
	if _, declared := l.Descriptor().Events[record.Event]; !declared {
		return nil
	}
	return l.Runtime().Hooks.ParseHook(record.Event, record.Payload)
}

func dedupe(names []string) (unique []string) {
	for _, name := range names {
		if !slices.Contains(unique, name) {
			unique = append(unique, name)
		}
	}
	return unique
}
