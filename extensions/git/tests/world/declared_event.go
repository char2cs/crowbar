package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	fakeevent "github.com/char2cs/crowbar/extensions/git/tests/fake/event"
)

const (
	eventPrefix  = "git."
	schemaSuffix = ".schema.json"
	eventsFolder = "events"
	manifestName = "crowbar.extension.yaml"
	parentFolder = ".."
)

type schema struct {
	Properties map[string]json.RawMessage `json:"properties"`
	Required   []string                   `json:"required"`
}

func checkDeclared(emitted []fakeevent.Event) (err error) {
	for _, event := range emitted {
		if refused := checkEvent(event); refused != nil {
			err = errors.Join(err, fmt.Errorf("event %s %s: %w", event.Name, event.Payload, refused))
		}
	}
	return err
}

func checkEvent(event fakeevent.Event) error {
	name := strings.TrimPrefix(event.Name, eventPrefix) + schemaSuffix
	raw, err := os.ReadFile(filepath.Join(extensionRoot(), eventsFolder, name))
	if err != nil {
		return err
	}
	var declared schema
	var sent map[string]json.RawMessage
	if err = errors.Join(json.Unmarshal(raw, &declared), json.Unmarshal([]byte(event.Payload), &sent)); err != nil {
		return err
	}
	for field := range sent {
		if _, known := declared.Properties[field]; !known {
			err = errors.Join(err, fmt.Errorf("%q is not declared", field))
		}
	}
	missing := slices.DeleteFunc(declared.Required, func(field string) bool { return sent[field] != nil })
	if len(missing) > 0 {
		err = errors.Join(err, fmt.Errorf("%q are missing", missing))
	}
	return err
}

func extensionRoot() (folder string) {
	folder = "."
	for range strings.Count(workingFolder(), string(filepath.Separator)) {
		if _, err := os.Stat(filepath.Join(folder, manifestName)); err == nil {
			return folder
		}
		folder = filepath.Join(folder, parentFolder)
	}
	return folder
}

func workingFolder() (folder string) {
	folder, _ = os.Getwd()
	return folder
}
