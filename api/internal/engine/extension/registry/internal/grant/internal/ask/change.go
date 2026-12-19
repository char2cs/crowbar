package ask

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

type Change struct {
	Grants    []capability.Permission
	Templates []string
	Tools     []string
}

func (c Change) Empty() bool {
	return len(c.Grants) == 0 && len(c.Templates) == 0 && len(c.Tools) == 0
}
