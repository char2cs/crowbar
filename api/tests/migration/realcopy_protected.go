package migration

import (
	"fmt"
	"os"
	"path/filepath"
)

func protectedNames() []string {
	return []string{".crowbar", ".claude", ".claude.json", ".codex", ".hermes"}
}

func protectedEnvs() []string {
	return []string{"CROWBAR_HOME", "CLAUDE_CONFIG_DIR", "CODEX_HOME", "HERMES_HOME"}
}

func protectedPaths() (
	paths []string,
	err error,
) {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("realcopy: user home: %w", err)
	}
	for _, name := range protectedNames() {
		paths = append(paths, filepath.Join(userHome, name))
	}
	for _, env := range protectedEnvs() {
		if value := os.Getenv(env); value != "" {
			paths = append(paths, value)
		}
	}
	return paths, nil
}
