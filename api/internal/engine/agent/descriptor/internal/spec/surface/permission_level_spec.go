package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

type PermissionLevelSpec struct {
	Apply          inject.Steps      `yaml:"apply"`
	Vars           map[string]string `yaml:"vars"`
	VarsAfterLeave map[string]string `yaml:"vars_after_leave"`
}
