package extkit

import (
	"errors"
	"fmt"
	"strings"
)

const (
	envBinary     = "CROWBAR_EXTKIT_BIN"
	flagExtension = "extension"
	flagCrowbar   = "crowbar"
	flagPrefix    = "-"
	flagSeparator = "="
)

var (
	ErrNoBinary  = errors.New("extkit: no crowbar binary: pass -crowbar or set " + envBinary)
	ErrNoHomeEnv = errors.New("extkit: no home environment variable name supplied")
	ErrNoPackage = errors.New("extkit: no extension package: pass -extension=<file.crowbar-ext>")
)

func LoadConfig(
	args []string,
	lookup func(string) string,
	homeEnv string,
) (
	config HarnessConfig,
	err error,
) {
	config.HomeEnv = homeEnv
	config.Package = flagValue(args, flagExtension)
	config.Binary = flagValue(args, flagCrowbar)
	if config.Binary == "" {
		config.Binary = strings.TrimSpace(lookup(envBinary))
	}
	if config.HomeEnv == "" {
		return HarnessConfig{}, fmt.Errorf("load config: %w", ErrNoHomeEnv)
	}
	if config.Binary == "" {
		return HarnessConfig{}, fmt.Errorf("load config: %w", ErrNoBinary)
	}
	if config.Package == "" {
		return HarnessConfig{}, fmt.Errorf("load config: %w", ErrNoPackage)
	}
	return config, nil
}

func flagValue(
	args []string,
	name string,
) string {
	for index, arg := range args {
		bare := strings.TrimPrefix(strings.TrimPrefix(arg, flagPrefix), flagPrefix)
		if bare == name && index+1 < len(args) {
			return args[index+1]
		}
		if value, found := strings.CutPrefix(bare, name+flagSeparator); found && bare != arg {
			return value
		}
	}
	return ""
}
