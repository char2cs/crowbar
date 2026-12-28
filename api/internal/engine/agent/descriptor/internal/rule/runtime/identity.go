package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckIdentity(d *spec.Descriptor) error {
	if d.ID == "" {
		return text.ErrMissingID
	}
	return nil
}
