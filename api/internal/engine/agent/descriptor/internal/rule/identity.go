package rule

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkIdentity(d *spec.Descriptor) error {
	if d.ID == "" {
		return fmt.Errorf("%w: missing id", ErrInvalidDescriptor)
	}
	return nil
}
