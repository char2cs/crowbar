package finish

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Screens interface {
	AtWork(
		d *spawn.AliasDescriptor,
		sessionID string,
	) bool
	AwaitRest(
		ctx context.Context,
		d *spawn.AliasDescriptor,
		sessionID string,
	) error
}
