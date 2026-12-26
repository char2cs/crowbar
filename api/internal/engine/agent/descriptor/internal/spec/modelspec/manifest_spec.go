package modelspec

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
)

const (
	DefaultModelManifestTimeoutMS = 10_000
	MaxModelManifestTimeoutMS     = 10_000
	DefaultModelManifestTTLMS     = 3_600_000
	MaxModelManifestTTLMS         = 24 * 60 * 60 * 1000
)

type ManifestSpec struct {
	URL       string                    `yaml:"url"`
	ItemsPath string                    `yaml:"items_path"`
	KeepWhen  *discover.ModelFieldMatch `yaml:"keep_when"`
	Item      discover.ModelItemMapping `yaml:"item"`
	TTLMS     int                       `yaml:"ttl_ms"`
	TimeoutMS int                       `yaml:"timeout_ms"`
}

func (s *ManifestSpec) EffectiveTimeoutMS() int {
	return cmp.Or(s.TimeoutMS, DefaultModelManifestTimeoutMS)
}

func (s *ManifestSpec) EffectiveTTLMS() int {
	return cmp.Or(s.TTLMS, DefaultModelManifestTTLMS)
}
