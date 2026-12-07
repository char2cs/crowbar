package spec

import "cmp"

const (
	DefaultModelManifestTimeoutMS = 10_000
	MaxModelManifestTimeoutMS     = 10_000
	DefaultModelManifestTTLMS     = 3_600_000
	MaxModelManifestTTLMS         = 24 * 60 * 60 * 1000
)

type ModelManifestSpec struct {
	URL       string           `yaml:"url"`
	ItemsPath string           `yaml:"items_path"`
	KeepWhen  *ModelFieldMatch `yaml:"keep_when"`
	Item      ModelItemMapping `yaml:"item"`
	TTLMS     int              `yaml:"ttl_ms"`
	TimeoutMS int              `yaml:"timeout_ms"`
}

func (s *ModelManifestSpec) EffectiveTimeoutMS() int {
	return cmp.Or(s.TimeoutMS, DefaultModelManifestTimeoutMS)
}

func (s *ModelManifestSpec) EffectiveTTLMS() int {
	return cmp.Or(s.TTLMS, DefaultModelManifestTTLMS)
}
