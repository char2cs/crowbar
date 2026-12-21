package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Transport interface {
	ForSurface(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Values,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	)
	AttachArgv(
		d *spawn.AliasDescriptor,
		tctx template.Values,
	) []string
}
