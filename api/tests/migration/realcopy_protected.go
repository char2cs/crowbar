package migration

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func protectedNames() []string {
	return []string{".claude", ".claude.json", ".codex", ".hermes"}
}

func protectedEnvs() []string {
	return []string{home.EnvVar, "CLAUDE_CONFIG_DIR", "CODEX_HOME", "HERMES_HOME"}
}

func protectedPaths() (
	paths []string,
	err error,
) {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("realcopy: user home: %w", err)
	}
	paths = append(paths, home.DefaultRootIn(userHome))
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
