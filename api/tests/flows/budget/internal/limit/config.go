package limit

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	EnvDedicated = "CROWBAR_BUDGET_DEDICATED"
	EnvPackage   = "CROWBAR_BUDGET_PACKAGE"
	dedicated    = "1"
)

var (
	ErrNotDedicated = errors.New("budget: not running on a dedicated runner")
	ErrNoPackage    = errors.New("budget: no extension package configured")
)

type Config struct {
	Binary  daemon.Binary
	Package string
}

func ConfigFromEnv(
	lookup func(string) string,
) (
	config Config,
	err error,
) {
	if lookup(EnvDedicated) != dedicated {
		return Config{}, fmt.Errorf("config: set %s=%s: %w", EnvDedicated, dedicated, ErrNotDedicated)
	}
	if config.Binary, err = daemon.LocateBinary(lookup); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if config.Package = lookup(EnvPackage); config.Package == "" {
		return Config{}, fmt.Errorf("config: set %s: %w", EnvPackage, ErrNoPackage)
	}
	return config, nil
}
