package script

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const EnvScript = "CROWBAR_FAKE_SCRIPT"

var ErrNoScript = errors.New("script: no script selected")

func FromEnv(
	lookup func(string) (string, bool),
) (
	selected Script,
	err error,
) {
	path, set := lookup(EnvScript)
	if !set || path == "" {
		return Script{}, fmt.Errorf("select script: %s: %w", EnvScript, ErrNoScript)
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Script{}, fmt.Errorf("select script: %s: %w", path, err)
	}
	return Parse(data)
}
