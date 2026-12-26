package planrule

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type plan struct {
	Folders map[string][]string `json:"folders"`
	Imports map[string][]string `json:"imports"`
}

func load(path string) (
	loaded plan,
	err error,
) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return plan{}, fmt.Errorf("plan: %w", err)
	}
	if err := json.Unmarshal(data, &loaded); err != nil {
		return plan{}, fmt.Errorf("plan: %s: %w", path, err)
	}
	return loaded, nil
}
