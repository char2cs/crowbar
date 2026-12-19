package modelcatalog

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Selection struct {
	Model           string
	Effort          string
	PermissionLevel string
}

func Models(d *descriptor.Descriptor) []string {
	if d == nil || d.Model == nil {
		return nil
	}
	return append([]string(nil), d.Model.Available...)
}
