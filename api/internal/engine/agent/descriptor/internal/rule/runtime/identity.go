package runtime

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckIdentity(d *spec.Descriptor) error {
	if d.ID == "" {
		return fmt.Errorf("%w: missing id", text.ErrInvalidDescriptor)
	}
	return nil
}
