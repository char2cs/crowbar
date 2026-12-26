package runtimespec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
)

type Spec struct {
	Transport string            `yaml:"transport"`
	API       api.Spec          `yaml:"api"`
	Hooks     HooksWire         `yaml:"hooks"`
	Spawn     session.SpawnSpec `yaml:"spawn"`
	Hotswap   bool              `yaml:"hotswap"`
}
