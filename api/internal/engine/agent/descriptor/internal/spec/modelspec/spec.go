package modelspec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

type Spec struct {
	Available []string                    `yaml:"available"`
	Discover  *discover.ModelDiscoverSpec `yaml:"discover"`
	Manifest  *ManifestSpec               `yaml:"manifest"`
	Strategy  string                      `yaml:"strategy"`
	Apply     inject.Steps                `yaml:"apply"`
	APIApply  inject.Steps                `yaml:"api_apply"`
	IDSplit   *IDSplit                    `yaml:"id_split"`
}
