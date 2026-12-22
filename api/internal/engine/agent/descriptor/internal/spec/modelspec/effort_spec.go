package modelspec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

const EffortFallbackKey = "*"

type EffortSpec struct {
	Available map[string][]string `yaml:"available"`
	Strategy  string              `yaml:"strategy"`
	Apply     inject.Steps        `yaml:"apply"`
	APIApply  inject.Steps        `yaml:"api_apply"`
}
