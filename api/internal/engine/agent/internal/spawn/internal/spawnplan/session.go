package spawnplan

import (
	"encoding/json"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	promptEvent   = "prompt"
	relayIDMarker = "{relay_id}"
)

func SessionAssignArg(
	d *descriptor.Descriptor,
) (
	arg string,
	declared bool,
) {
	if d.Session.Assign == nil || d.Session.Assign.Arg == "" {
		return "", false
	}
	return d.Session.Assign.Arg, true
}

func ResumeArg(
	d *descriptor.Descriptor,
) (
	arg string,
	declared bool,
) {
	if d.Session.Resume == nil || d.Session.Resume.Arg == "" {
		return "", false
	}
	return d.Session.Resume.Arg, true
}

func SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	event := d.Events[promptEvent]
	fresh := sendsPinRelay(len(event.Fresh), func(index int) any { return event.Fresh[index].Send })
	return fresh || sendsPinRelay(len(event.Resume), func(index int) any { return event.Resume[index].Send })
}

func sendsPinRelay(
	count int,
	sendAt func(index int) any,
) bool {
	for index := range count {
		raw, err := json.Marshal(sendAt(index))
		if err != nil {
			continue
		}
		text := string(raw)
		if strings.Contains(text, relayIDMarker) || strings.Contains(text, spawnarg.ServersPlaceholder) {
			return true
		}
	}
	return false
}

func RefusedResume(
	d *descriptor.Descriptor,
	exitCode int,
	output string,
	find func(output, needle string) (string, bool),
) (
	line string,
	refused bool,
) {
	declared := d.Session.Refused
	if declared == nil || exitCode != declared.ExitCode {
		return "", false
	}
	for _, needle := range declared.Needles {
		if line, found := find(output, needle); found {
			return line, true
		}
	}
	return "", false
}
