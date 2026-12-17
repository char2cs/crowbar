package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	yaml "gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

//go:embed default.yaml
var defaultConfigBytes []byte

type Config struct {
	Config Data `yaml:"config"`
}

var get = sync.OnceValue(compute)

func Get() *Config {
	return get()
}

func compute() (
	cfg *Config,
) {
	cfg = defaults()
	userBytes, err := readUserConfig()
	if err != nil {
		return cfg
	}
	if err := yaml.Unmarshal(userBytes, cfg); err != nil {
		return defaults()
	}
	return cfg
}

func GetPrompts() Prompts {
	return Get().Config.Prompts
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
) {
	cfg = &Config{}
	if err := yaml.Unmarshal(defaultConfigBytes, cfg); err != nil {
		panic("config: failed to parse embedded default.yaml: " + err.Error())
	}
	return cfg
}
