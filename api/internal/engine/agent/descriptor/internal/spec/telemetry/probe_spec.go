package telemetry

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

type ProbeSpec struct {
	Format         string            `yaml:"format"`
	Command        []string          `yaml:"command"`
	TimeoutMS      int               `yaml:"timeout_ms"`
	MaxStdoutBytes int               `yaml:"max_stdout_bytes"`
	MaxStderrBytes int               `yaml:"max_stderr_bytes"`
	Fields         map[string]string `yaml:"fields"`
}

func (p *ProbeSpec) EffectiveTimeoutMS() int {
	return cmp.Or(p.TimeoutMS, catalog.DefaultCatalogTimeoutMS)
}

func (p *ProbeSpec) EffectiveMaxStdoutBytes() int {
	return cmp.Or(p.MaxStdoutBytes, catalog.DefaultCatalogMaxStdoutBytes)
}

func (p *ProbeSpec) EffectiveMaxStderrBytes() int {
	return cmp.Or(p.MaxStderrBytes, catalog.DefaultCatalogMaxStderrBytes)
}
