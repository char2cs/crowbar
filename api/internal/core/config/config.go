package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	yaml "gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

//go:embed default.yaml
var defaultConfigBytes []byte

type Config struct {
	Config Data `yaml:"config"`
}

func Load() (
	cfg *Config,
	err error,
) {
	cfg, err = defaults()
	if err != nil {
		return nil, err
	}
	userBytes, err := readUserConfig()
	if err != nil {
		return cfg, nil
	}
	if err := yaml.Unmarshal(userBytes, cfg); err != nil {
		return defaults()
	}
	return cfg, nil
}

func LoadPrompts() (
	Prompts,
	error,
) {
	cfg, err := Load()
	if err != nil {
		return Prompts{}, err
	}
	return cfg.Config.Prompts, nil
}

func readUserConfig() (
	[]byte,
	error,
) {
	h, err := home.Resolve()
	if err != nil {
		return nil, fmt.Errorf("config: resolve home: %w", err)
	}
	configBytes, err := os.ReadFile(filepath.Clean(h.Config()))
	if err != nil {
		return nil, fmt.Errorf("config: read user config: %w", err)
	}
	return configBytes, nil
}

func defaults() (
	cfg *Config,
	err error,
) {
	cfg = &Config{}
	if err := yaml.Unmarshal(defaultConfigBytes, cfg); err != nil {
		return nil, fmt.Errorf("config: parse embedded default.yaml: %w", err)
	}
	return cfg, nil
}
