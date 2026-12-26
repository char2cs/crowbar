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
	envFakes     = "CROWBAR_FLOWS_FAKES"
)

var (
	ErrNotDedicated = errors.New("budget: not running on a dedicated runner")
	ErrNoPackage    = errors.New("budget: no extension package configured")
	ErrNoFakes      = errors.New("budget: no fake providers configured")
)

type Config struct {
	Binary  daemon.Binary
	Package string
	Fakes   string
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
	if config.Fakes = lookup(envFakes); config.Fakes == "" {
		return Config{}, fmt.Errorf("config: set %s: %w", envFakes, ErrNoFakes)
	}
	return config, nil
}
