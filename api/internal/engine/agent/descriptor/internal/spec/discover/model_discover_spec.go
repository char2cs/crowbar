package discover

import (
	"cmp"
)

const (
	ModelDiscoverAdapterJSON = "json"

	DefaultModelDiscoverTimeoutMS      = 10_000
	MaxModelDiscoverTimeoutMS          = 30_000
	DefaultModelDiscoverMaxStdoutBytes = 4 << 20
	MaxModelDiscoverMaxStdoutBytes     = 4 << 20
)

type ModelDiscoverSpec struct {
	Command        []string          `yaml:"command"`
	API            *ModelDiscoverAPI `yaml:"api"`
	Adapter        string            `yaml:"adapter"`
	ItemsPath      string            `yaml:"items_path"`
	KeepWhen       *ModelFieldMatch  `yaml:"keep_when"`
	OrderBy        string            `yaml:"order_by"`
	DefaultWhen    *ModelFieldMatch  `yaml:"default_when"`
	CurrentID      string            `yaml:"current_id"`
	Item           ModelItemMapping  `yaml:"item"`
	TimeoutMS      int               `yaml:"timeout_ms"`
	MaxStdoutBytes int               `yaml:"max_stdout_bytes"`
}

func (s *ModelDiscoverSpec) EffectiveTimeoutMS() int {
	return cmp.Or(s.TimeoutMS, DefaultModelDiscoverTimeoutMS)
}

func (s *ModelDiscoverSpec) EffectiveMaxStdoutBytes() int {
	return cmp.Or(s.MaxStdoutBytes, DefaultModelDiscoverMaxStdoutBytes)
}
