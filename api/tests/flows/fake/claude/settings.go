package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const statusLineEvent = "statusLine"

func LoadHooks(
	location string,
) (
	hooks Hooks,
	err error,
) {
	hooks = Hooks{}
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
		hooks[statusLineEvent] = []Registration{{Hook: file.StatusLine}}
	}
	return hooks, nil
}

func registrationsOf(
	matchers []settingsMatcher,
) (
	registrations []Registration,
) {
	for _, matcher := range matchers {
		for _, hook := range matcher.Hooks {
			registrations = append(registrations, Registration{Matcher: matcher.Matcher, Hook: hook})
		}
	}
	return registrations
}
