package lookup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Lifecycle interface {
	Refresh(
		ctx context.Context,
		d *descriptor.Descriptor,
		home string,
	) <-chan struct{}
	RefreshManifest(
		ctx context.Context,
		d *descriptor.Descriptor,
		home string,
		embedded []byte,
	)
	Forget(
		id string,
		home string,
	) error
	Close()
}
