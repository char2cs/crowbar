package conform

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	stepHooks      = "hooks"
	telemetryEvent = "telemetry"
)

func (l *live) hookStep() Step {
	records := l.hooks.records()
	if len(records) == 0 {
		return l.silentHooks()
	}
	names := make([]string, 0, len(records))
	for _, record := range records {
		if err := l.parseHook(record); err != nil {
			return fail(stepHooks, fmt.Sprintf("%s: %v", record.event, err))
		}
		names = append(names, record.event)
	}
	return pass(stepHooks, "delivered and parsed: "+strings.Join(dedupe(names), ", "))
}

func (l *live) silentHooks() Step {
	if l.opts.Turn {
		return fail(stepHooks, "no hook ever reached the relay")
	}
	return skip(stepHooks, "no hook fired at boot; this provider reports on the first turn (--turn)")
}

func (l *live) parseHook(record hookRecord) error {
	if record.event == telemetryEvent {
		return l.runtime.Hooks.ParseTelemetry(record.payload, time.Now())
	}
	if _, declared := l.descriptor.Events[record.event]; !declared {
		return nil
	}
	return l.runtime.Hooks.ParseHook(record.event, record.payload)
}

func dedupe(names []string) (unique []string) {
	for _, name := range names {
		if !slices.Contains(unique, name) {
			unique = append(unique, name)
		}
	}
	return unique
}
