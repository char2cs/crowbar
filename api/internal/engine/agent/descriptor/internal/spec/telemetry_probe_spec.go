package spec

import "cmp"

type TelemetryProbeSpec struct {
	Format         string            `yaml:"format"`
	Command        []string          `yaml:"command"`
	TimeoutMS      int               `yaml:"timeout_ms"`
	MaxStdoutBytes int               `yaml:"max_stdout_bytes"`
	MaxStderrBytes int               `yaml:"max_stderr_bytes"`
	Fields         map[string]string `yaml:"fields"`
}

func (p *TelemetryProbeSpec) EffectiveTimeoutMS() int {
	return cmp.Or(p.TimeoutMS, DefaultCatalogTimeoutMS)
}

func (p *TelemetryProbeSpec) EffectiveMaxStdoutBytes() int {
	return cmp.Or(p.MaxStdoutBytes, DefaultCatalogMaxStdoutBytes)
}

func (p *TelemetryProbeSpec) EffectiveMaxStderrBytes() int {
	return cmp.Or(p.MaxStderrBytes, DefaultCatalogMaxStderrBytes)
}
