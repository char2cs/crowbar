package spec

import "cmp"

const (
	DefaultCatalogTimeoutMS         = 10_000
	DefaultCatalogMaxStdoutBytes    = 4 << 20
	DefaultCatalogMaxStderrBytes    = 256 << 10
	DefaultCatalogMaxItems          = 200
	DefaultCatalogDetailConcurrency = 4

	MaxCatalogTimeoutMS         = 10_000
	MaxCatalogStdoutBytes       = 4 << 20
	MaxCatalogStderrBytes       = 256 << 10
	MaxCatalogItems             = 200
	MaxCatalogDetailConcurrency = 4
)

type SlashCatalogSpec struct {
	Completeness   CatalogCompleteness   `yaml:"completeness"`
	TimeoutMS      int                   `yaml:"timeout_ms"`
	MaxStdoutBytes int                   `yaml:"max_stdout_bytes"`
	MaxStderrBytes int                   `yaml:"max_stderr_bytes"`
	MaxItems       int                   `yaml:"max_items"`
	Pipeline       CatalogPipelineSpec   `yaml:"pipeline"`
	Builtins       []CatalogBuiltin      `yaml:"builtins"`
	Workspace      []CatalogWorkspaceDir `yaml:"workspace"`
}

func (s *SlashCatalogSpec) EffectiveTimeoutMS() int {
	return cmp.Or(s.TimeoutMS, DefaultCatalogTimeoutMS)
}

func (s *SlashCatalogSpec) EffectiveMaxStdoutBytes() int {
	return cmp.Or(s.MaxStdoutBytes, DefaultCatalogMaxStdoutBytes)
}

func (s *SlashCatalogSpec) EffectiveMaxStderrBytes() int {
	return cmp.Or(s.MaxStderrBytes, DefaultCatalogMaxStderrBytes)
}

func (s *SlashCatalogSpec) EffectiveMaxItems() int {
	return cmp.Or(s.MaxItems, DefaultCatalogMaxItems)
}
