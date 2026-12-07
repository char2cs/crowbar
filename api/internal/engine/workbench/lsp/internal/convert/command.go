package convert

import (
	"encoding/json"
	"fmt"
)

func commandName(
	raw json.RawMessage,
) (
	name string,
	err error,
) {
	var cmd struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(raw, &cmd); err != nil {
		return "", fmt.Errorf("convert: command identifier: %w", err)
	}
	return cmd.Command, nil
}

func entryName(
	entry map[string]json.RawMessage,
) string {
	if title, ok := entry["title"]; ok {
		return string(title)
	}
	return string(entry["range"])
}
