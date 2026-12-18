package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
)

const StatusLineEvent = "statusLine"

func LoadHooks(
	location string,
) (
	hooks hook.Hooks,
	err error,
) {
	hooks = hook.Hooks{}
	if location == "" {
		return hooks, nil
	}
	raw, err := os.ReadFile(filepath.Clean(location))
	if err != nil {
		return nil, fmt.Errorf("load hooks: %w", err)
	}
	var file settingsFile
	if err = json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("load hooks: %s: %w", location, err)
	}
	for event, matchers := range file.Hooks {
		hooks[event] = registrationsOf(matchers)
	}
	if file.StatusLine.Command != "" || file.StatusLine.URL != "" {
		hooks[StatusLineEvent] = []hook.Registration{{Hook: file.StatusLine}}
	}
	return hooks, nil
}

func registrationsOf(
	matchers []settingsMatcher,
) (
	registrations []hook.Registration,
) {
	for _, matcher := range matchers {
		for _, command := range matcher.Hooks {
			registrations = append(registrations, hook.Registration{Matcher: matcher.Matcher, Hook: command})
		}
	}
	return registrations
}
