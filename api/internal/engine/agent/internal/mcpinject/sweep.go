package mcpinject

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/paths"
)

const anyName = "*"

func SweepLeftovers(
	crowbarHome string,
	configFile string,
) error {
	pattern := filepath.Join(paths.RunnerDir(crowbarHome, anyName, anyName, anyName), configFile)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("mcpinject: sweep: %w", err)
	}
	for _, match := range matches {
		if err = os.Remove(match); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("mcpinject: sweep: %w", err)
		}
	}
	return nil
}
