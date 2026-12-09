package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type Target struct {
	Descriptor *mapping.AliasDescriptor
	Cwd        string
}
