package inventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Refresher interface {
	Refresh(
		ctx context.Context,
		d *descriptor.Descriptor,
	)
	Forget(id string) error
}
